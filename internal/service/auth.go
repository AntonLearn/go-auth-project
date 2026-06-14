// Package service реализует слой ядра бизнес-логики приложения (Service Layer).
// Он отвечает за высокоуровневые сценарии использования (Use Cases), аутентификацию
// пользователей, проверку криптографических хэшей паролей, генерацию сессионных
// токенов и агрегацию логики из слоев данных и утилит.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/antonlearn/go-auth-project/internal/model"
	"github.com/antonlearn/go-auth-project/internal/repository"
	"github.com/antonlearn/go-auth-project/pkg/hash"
	"github.com/antonlearn/go-auth-project/pkg/logger"
	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
)

// TokenPair инкапсулирует пару токенов для клиента.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// Claims описывает полезную нагрузку нашего JWT.
type Claims struct {
	jwt.RegisteredClaims
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
}

type AuthService struct {
	repo      repository.UserRepository // Ссылаемся на твой глобальный интерфейс из пакета repository
	hasher    hash.PasswordHasher
	log       logger.Interface
	secretKey string
}

func NewAuthService(repo repository.UserRepository, hasher hash.PasswordHasher, log logger.Interface, secretKey string) *AuthService {
	return &AuthService{
		repo:      repo,
		hasher:    hasher,
		log:       log,
		secretKey: secretKey,
	}
}

// Authenticate проверяет пользователя или автоматически регистрирует нового.
func (s *AuthService) Authenticate(ctx context.Context, input model.SignInInput) (*TokenPair, error) {
	var user *model.User
	var err error

	user, err = s.repo.GetByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			s.log.Infof("[INFO] Пользователь %s не найден. Запускаем процесс автоматической регистрации.", input.Email)

			// Хэшируем пароль для нового пользователя (используем стандартный cost = 10)
			hashedPassword, err := s.hasher.GenerateHash(input.Password, 10)
			if err != nil {
				s.log.Errorf("[ERROR] Не удалось сгенерировать хэш пароля: %v.", err)
				return nil, fmt.Errorf("failed to hash password: %w", err)
			}

			// Создаем аккаунт в базе данных
			newUser := &model.User{
				Email:        input.Email,
				PasswordHash: hashedPassword,
			}

			// Предполагаем, что метод Create записывает ID обратно в структуру
			if err := s.repo.Create(ctx, newUser); err != nil {
				s.log.Errorf("[ERROR] Ошибка создания пользователя %s в базе: %v.", input.Email, err)
				return nil, fmt.Errorf("failed to create user: %w", err)
			}

			user = newUser
			s.log.Infof("[INFO] Новый пользователь %s (ID: %d) успешно зарегистрирован.", user.Email, user.ID)
		} else {
			return nil, err
		}
	} else {
		// Если пользователь существует — проверяем пароль
		if err := s.hasher.Compare(user.PasswordHash, input.Password); err != nil {
			s.log.Warnf("[WARN] Попытка входа с неверным паролем для пользователя %s.", input.Email)
			return nil, ErrInvalidCredentials
		}
		s.log.Infof("[INFO] Пользователь %s успешно прошел проверку пароля.", input.Email)
	}

	// Генерируем полноценную пару токенов
	return s.generateTokenPair(user.ID, user.Email)
}

// RefreshToken принимает старый рефреш-токен, валидирует его и выдает новую пару токенов.
func (s *AuthService) RefreshToken(tokenStr string) (*TokenPair, error) {
	claims := &Claims{}

	// Исправлена сигнатура замыкания: вместо any теперь возвращается error
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.secretKey), nil
	})

	if err != nil || !token.Valid {
		s.log.Warnf("[WARN] Попытка использования невалидного Refresh токена: %v.", err)
		return nil, ErrInvalidToken
	}

	s.log.Infof("[INFO] Сводка рефреша: Токен для пользователя %s признан валидным. Обновляем сессию.", claims.Email)
	return s.generateTokenPair(claims.UserID, claims.Email)
}

// DeleteAccount производит криптографическую валидацию пришедшего Access-токена,
// извлекает ID пользователя и передает команду на удаление в слой данных (Repository).
func (s *AuthService) DeleteAccount(ctx context.Context, accessTokenStr string) error {
	claims := &Claims{}

	// Декодируем и проверяем подпись Access-токена с помощью нашего секретного ключа
	token, err := jwt.ParseWithClaims(accessTokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		// Проверяем, что алгоритм подписи соответствует ожидаемому HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.secretKey), nil
	})

	// Если парсинг не удался или токен просрочен/подделан — блокируем операцию
	if err != nil || !token.Valid {
		s.log.Warnf("[WARN] Неавторизованная попытка удаления аккаунта. Токен невалиден или протух.")
		return ErrInvalidToken
	}

	// Выводим в лог информацию о легитимном запросе на деактивацию
	s.log.Infof("[INFO] Получен проверенный запрос на удаление аккаунта от пользователя ID: %d (%s).", claims.UserID, claims.Email)

	// Делегируем фактическое удаление строчки из таблицы базе данных через слой репозитория
	if err := s.repo.Delete(ctx, claims.UserID); err != nil {
		s.log.Errorf("[ERROR] Сбой удаления аккаунта ID %d на этапе работы с БД: %v.", claims.UserID, err)
		return fmt.Errorf("failed to process account deletion in database: %w", err)
	}

	s.log.Infof("[SUCCESS] Бизнес-сценарий удаления аккаунта для %s полностью выполнен.", claims.Email)
	return nil
}

// Внутренний хелпер для сборки пары токенов (Access и Refresh)
func (s *AuthService) generateTokenPair(userID int, email string) (*TokenPair, error) {
	// Access Token (короткий — 15 минут)
	accessClaims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		UserID: userID,
		Email:  email,
	}
	// Передаем конкретный экземпляр метода подписи jwt.SigningMethodHS256
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessStr, err := accessToken.SignedString([]byte(s.secretKey))
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	// Refresh Token (длинный — 7 дней)
	refreshClaims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		UserID: userID,
		Email:  email,
	}
	// Передаем конкретный экземпляр метода подписи jwt.SigningMethodHS256
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshStr, err := refreshToken.SignedString([]byte(s.secretKey))
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
	}, nil
}
