package main

import (
	"flag"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	passFlag := flag.String("pass", "", "Пароль для хеширования")
	flag.Parse()

	password := *passFlag

	if password == "" {
		fmt.Print("Введите пароль для хеширования: ")
		_, err := fmt.Scanln(&password)
		if err != nil || password == "" {
			fmt.Println("\n[ERROR] Пароль не может быть пустым")
			os.Exit(1)
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Printf("[ERROR] Не удалось сгенерировать хэш: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n========================================================")
	fmt.Printf("Чистый пароль: %s\n", password)
	fmt.Printf("Хэш для БД:    %s\n", string(hash))
	fmt.Println("========================================================")
}
