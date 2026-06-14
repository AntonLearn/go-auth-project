// Package repository определяет контракты (интерфейсы) слоев хранения данных.
// Он задает правила взаимодействия бизнес-логики с источниками данных
// независимо от конкретной реализации СУБД (PostgreSQL, MySQL, In-Memory).
package repository

import (
	"context"
	"errors"

	"github.com/antonlearn/go-auth-project/internal/model"
)

// ErrUserNotFound возвращается, если запись пользователя отсутствует в любом типе хранилища.
var ErrUserNotFound = errors.New("user not found")

// UserRepository описывает контракт для работы с таблицей пользователей.
type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id int) error
}
