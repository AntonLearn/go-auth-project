// Package hash предоставляет инструменты для безопасного шифрования данных.
// Он инкапсулирует алгоритм криптографического хеширования паролей Bcrypt,
// реализуя абстрактный интерфейс для генерации и сравнения защищенных хешей.
package hash

import (
	"golang.org/x/crypto/bcrypt"
)

// PasswordHasher задает контракт для безопасного хеширования и проверки паролей.
type PasswordHasher interface {
	Compare(hash, password string) error
	GenerateHash(password string, cost int) (string, error)
}

type BcryptHasher struct{}

func NewBcryptHasher() *BcryptHasher {
	return &BcryptHasher{}
}

// Compare сравнивает чистый пароль с его криптографическим хешем.
func (h *BcryptHasher) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// GenerateHash создает безопасный Bcrypt-хеш из строки чистого пароля с заданным уровнем стоимости (cost).
func (h *BcryptHasher) GenerateHash(password string, cost int) (string, error) {
	hashpassword, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(hashpassword), nil
}
