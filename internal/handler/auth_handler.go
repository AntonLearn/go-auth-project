package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/antonlearn/go-auth-project/internal/model"
	"github.com/antonlearn/go-auth-project/internal/service"
	"github.com/antonlearn/go-auth-project/pkg/logger"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	authService *service.AuthService
	log         logger.Interface
	validate    *validator.Validate
}

func NewAuthHandler(authService *service.AuthService, log logger.Interface) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		log:         log,
		validate:    validator.New(),
	}
}

// RegisterRoutes настраивает маршруты приложения, используя декларативный синтаксис Go 1.22+
func (h *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	// ДОБАВЛЕНО: Обработчик для корневого URL.
	// Строгий синтаксис "GET /" перехватит ТОЛЬКО чистый корень и сделает редирект на форму входа.
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/signin", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /api/signin", h.SignInPage)
	mux.HandleFunc("POST /api/signin", h.SignIn)
	mux.HandleFunc("POST /api/refresh", h.Refresh)

	// Декларативный роут Go 1.22+ для удаления аккаунта методом POST
	mux.HandleFunc("POST /api/user/delete", h.DeleteAccount)
}

func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
	var input model.SignInInput
	contentType := r.Header.Get("Content-Type")
	isForm := strings.HasPrefix(contentType, "application/x-www-form-urlencoded")

	if isForm {
		if err := r.ParseForm(); err != nil {
			h.renderSignIn(w, "Неверный формат данных формы")
			return
		}
		input.Email = r.FormValue("email")
		input.Password = r.FormValue("password")
	} else {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
	}

	if err := h.validate.Struct(input); err != nil {
		if isForm {
			h.renderSignIn(w, "Пожалуйста, введите корректный E-mail и пароль")
			return
		}
		http.Error(w, "validation failed", http.StatusBadRequest)
		return
	}

	tokens, err := h.authService.Authenticate(r.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			if isForm {
				h.renderSignIn(w, "Неверный e-mail или пароль")
				return
			}
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Устанавливаем куки при первичной авторизации
	h.setTokenCookies(w, tokens)

	if isForm {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = successTemplate.Execute(w, map[string]interface{}{"Email": input.Email})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"message":       "successfully authenticated",
	})
}

// Refresh реализует паттерн Rolling Sessions (Скользящие сессии)
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	h.log.Infof("[INFO] Запрос на пролонгацию сессии (Refresh) от IP %s.", r.RemoteAddr)

	var refreshToken string

	// 1. Ищем токен в Cookie, если нет — смотрим JSON-body
	cookie, err := r.Cookie("refresh_token")
	if err == nil {
		refreshToken = cookie.Value
	} else {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			refreshToken = body["refresh_token"]
		}
	}

	if refreshToken == "" {
		h.log.Warnf("[WARN] Токен обновления отсутствует в запросе.")
		http.Error(w, "refresh token is required", http.StatusBadRequest)
		return
	}

	// 2. Валидируем в сервисе. Если 7 дней прошло, вернется ErrInvalidToken
	newTokens, err := h.authService.RefreshToken(refreshToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidToken) {
			h.log.Warnf("[WARN] Сессия пользователя истекла или токен поврежден.")

			// На всякий случай зачищаем протухшие куки на клиенте
			h.clearTokenCookies(w)

			http.Error(w, "session expired, please login again", http.StatusUnauthorized)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// 3. Скользящее продление: переустанавливаем куки со свежим временем жизни!
	h.setTokenCookies(w, newTokens)

	h.log.Infof("[INFO] Сессия успешно продлена еще на 7 дней.")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"access_token":  newTokens.AccessToken,
		"refresh_token": newTokens.RefreshToken,
		"message":       "session successfully rolled forward",
	})
}

// DeleteAccount извлекает токен доступа, отправляет его в сервис бизнес-логики
// и полностью стирает куки пользователя из браузера в случае успеха.
func (h *AuthHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	h.log.Infof("[INFO] Получен запрос на деактивацию профиля от IP %s.", r.RemoteAddr)

	// 1. Достаем access_token из Cookie файлов для авторизации операции
	cookie, err := r.Cookie("access_token")
	if err != nil {
		h.log.Warnf("[WARN] Отказ в удалении: кука access_token отсутствует.")
		http.Error(w, "unauthorized: access token is required", http.StatusUnauthorized)
		return
	}

	// 2. Передаем токен в сервисный слой для парсинга, валидации и удаления из БД
	err = h.authService.DeleteAccount(r.Context(), cookie.Value)
	if err != nil {
		if errors.Is(err, service.ErrInvalidToken) {
			h.log.Warnf("[WARN] Не удалось удалить аккаунт: предоставлен невалидный токен.")
			http.Error(w, "unauthorized: invalid token", http.StatusUnauthorized)
			return
		}

		h.log.Errorf("[ERROR] Внутренняя ошибка сервиса при удалении аккаунта: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// 3. Стираем сессионные куки на стороне клиента (пользователь разлогинен)
	h.clearTokenCookies(w)
	h.log.Infof("[SUCCESS] Аккаунт удален, куки успешно зачищены.")

	// Возвращаем JSON ответ клиенту
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "account has been permanently deleted",
	})
}

// Вспомогательный метод для красивой установки кук
func (h *AuthHandler) setTokenCookies(w http.ResponseWriter, tokens *service.TokenPair) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    tokens.AccessToken,
		Path:     "/",
		Expires:  time.Now().Add(15 * time.Minute),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		Path:     "/",
		Expires:  time.Now().Add(7 * 24 * time.Hour), // Сдвигаем на 7 дней от текущего момента
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// Вспомогательный метод для удаления кук при ошибке/логауте
func (h *AuthHandler) clearTokenCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
	})
}

func (h *AuthHandler) renderSignIn(w http.ResponseWriter, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = signInTemplate.Execute(w, map[string]interface{}{"Error": errMsg})
}

func (h *AuthHandler) SignInPage(w http.ResponseWriter, r *http.Request) {
	h.renderSignIn(w, "")
}
