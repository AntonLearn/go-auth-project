// Package repository реализует слой доступа к данным (Data Access Layer).
// Он отвечает за низкоуровневое взаимодействие с СУБД PostgreSQL, управление
// пулом соединений, выполнение SQL-запросов и автоматическое накатывание
// встроенных в бинарный файл SQL-миграций при старте приложения.
package repository

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/antonlearn/go-auth-project/internal/model"
	"github.com/antonlearn/go-auth-project/pkg/logger"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
)

type PostgresUserRepository struct {
	db  *sql.DB
	log logger.Interface
}

// NewPostgresUserRepository initializes connection pool with PostgreSQL and applies database migrations.
func NewPostgresUserRepository(dsn string, log logger.Interface, embedFS embed.FS) (*PostgresUserRepository, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open db connection: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	repo := &PostgresUserRepository{
		db:  db,
		log: log,
	}

	if err := repo.runMigrations(embedFS); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return repo, nil
}

func (r *PostgresUserRepository) runMigrations(embedFS embed.FS) error {
	r.log.Info("[START] Инициализация встроенных миграций СУБД.")

	sourceDriver, err := iofs.New(embedFS, ".")
	if err != nil {
		return fmt.Errorf("could not create embed iofs source driver: %w", err)
	}

	dbDriver, err := postgres.WithInstance(r.db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("could not create postgres migration driver: %w", err)
	}

	m, err := migrate.NewWithInstance(
		"iofs", sourceDriver,
		"postgres", dbDriver,
	)
	if err != nil {
		return fmt.Errorf("could not initialize migration instance: %w", err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			r.log.Info("[SUCCESS] Схема базы данных актуальна. Изменений не обнаружено.")
			return nil
		}
		return fmt.Errorf("migration up failed: %w", err)
	}

	r.log.Info("[SUCCESS] Все миграции (включая создание таблиц пользователей и сессий) успешно применены.")
	return nil
}

// GetByEmail осуществляет поиск пользователя в базе данных по его почтовому адресу.
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, email, password_hash FROM users WHERE email = $1;`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.PasswordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		r.log.Errorf("[ERROR] Ошибка выполнения SQL для %s: %v.", email, err)
		return nil, fmt.Errorf("database query error: %w", err)
	}

	return &user, nil
}

// Create добавляет новую запись пользователя в СУБД и возвращает сгенерированный базой данных ID.
func (r *PostgresUserRepository) Create(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id;`

	err := r.db.QueryRowContext(ctx, query, user.Email, user.PasswordHash).Scan(&user.ID)
	if err != nil {
		r.log.Errorf("[ERROR] Ошибка при создании записи пользователя %s: %v.", user.Email, err)
		return fmt.Errorf("database insert error: %w", err)
	}

	return nil
}

// Delete выполняет физическое удаление пользователя из таблицы users по его идентификатору (ID).
// Метод защищен контекстом на случай непредвиденного разрыва соединения или таймаута запроса.
func (r *PostgresUserRepository) Delete(ctx context.Context, id int) error {
	// Пишем чистый SQL-запрос для удаления записи по первичному ключу.
	// Благодаря каскадным внешним ключам (если они настроены в сессиях через ON DELETE CASCADE),
	// все связанные сессии пользователя в базе данных также удалятся автоматически.
	query := `DELETE FROM users WHERE id = $1;`

	// Выполняем SQL-запрос с передачей контекста и ID пользователя
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		// Обязательно логируем системную ошибку базы данных для упрощения отладки
		r.log.Errorf("[ERROR] Критический сбой при выполнении SQL удаления для пользователя ID %d: %v.", id, err)
		return fmt.Errorf("database delete execution failed: %w", err)
	}

	// Проверяем количество строк, затронутых нашей операцией
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		r.log.Errorf("[ERROR] Не удалось получить количество затронутых строк для ID %d: %v.", id, err)
		return fmt.Errorf("failed to fetch rows affected count: %w", err)
	}

	// Если база данных вернула 0 измененных строк, значит пользователя с таким ID просто не существовало
	if rowsAffected == 0 {
		r.log.Warnf("[WARN] Попытка удаления несуществующего пользователя с ID %d.", id)
		return ErrUserNotFound
	}

	// Если мы здесь, значит удаление прошло успешно
	r.log.Infof("[SUCCESS] Пользователь с ID %d успешно стерт из базы данных.", id)
	return nil
}

// Close штатно закрывает пул дескрипторов соединений с СУБД.
func (r *PostgresUserRepository) Close() error {
	r.log.Info("[SHUTDOWN] Закрытие пула соединений PostgreSQL.")
	return r.db.Close()
}
