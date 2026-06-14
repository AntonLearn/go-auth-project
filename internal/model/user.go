// Package model определяет базовые структуры данных, доменные сущности
// и модели ввода-вывода (DTO), используемые во всех слоях приложения.
package model

// User описывает доменную сущность пользователя в системе.
type User struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"` // Хеш пароля скрываем из JSON-ответов
}

// SignInInput описывает структуру входящих данных для формы авторизации.
type SignInInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
