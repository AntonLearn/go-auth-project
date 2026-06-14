# Переменные проекта
MIGRATIONS_DIR=./migrations
APP_MAIN=./cmd/app/main.go
BUILD_DIR=./bin
BINARY_NAME=app

# Урл локальной базы данных для утилиты migrate (изменен под твою auth_db)
DB_URL_LOCAL=postgres://postgres:secret_password@localhost:5432/auth_db?sslmode=disable

.PHONY: help dev prod create-migration db-up db-down db-reset db-migrate-up db-migrate-down gen-hash build run clean

# Команда по умолчанию
help:
	@echo "🔥 СЦЕНАРИИ ЗАПУСКА:"
	@echo "  make dev                      - [ГИБРИД] Поднять БД в Docker + запустить приложение локально"
	@echo "  make prod                     - [ПОЛНЫЙ DOCKER] Запустить ВСЁ внутри Docker (БД + Приложение)"
	@echo "  make db-down                  - Остановить все контейнеры (и БД, и приложение)"
	@echo "  make db-reset                 - Полный сброс базы данных и Docker-дисков (очистка)"
	@echo "---"
	@echo "🛠️ УТИЛИТЫ И СБОРКА:"
	@echo "  make create-migration name=имя - Создать новую пару .up.sql и .down.sql"
	@echo "  make db-migrate-up            - Накатить все миграции (UP) через чистый Docker"
	@echo "  make db-migrate-down          - Полностью откатить все миграции (DOWN) через чистый Docker"
	@echo "  make gen-hash pass=пароль     - Сгенерировать bcrypt-хэш для миграций/БД"
	@echo "  make build                    - Скомпилировать приложение в бинарник $(BINARY_NAME)"
	@echo "  make clean                    - Удалить скомпилированный бинарник"

# ==============================================================================
# АВТОМАТИЗИРОВАННЫЕ СЦЕНАРИИ
# ==============================================================================

# Вариант 1. Разработка: запускает БД в фоне, ждет 2 секунды и стартует Go-приложение
dev: db-up
	@echo "Ожидание инициализации базы данных..."
	@sleep 2
	@echo "Запуск приложения локально..."
	@$(MAKE) run

# Вариант 2. Продакшн: собирает и запускает абсолютно всё внутри Docker Compose
prod:
	@echo "Сборка и запуск всего проекта в Docker..."
	docker compose up --build -d
	@echo "[SUCCESS] Всё приложение поднято в Docker!"

# ==============================================================================
# РАБОТА С КОНТЕЙНЕРАМИ И МИГРАЦИЯМИ
# ==============================================================================

db-up:
	@echo "Запуск PostgreSQL в Docker..."
	docker compose up postgres_db -d

db-down:
	@echo "Остановка всех контейнеров проекта..."
	docker compose down

db-reset:
	@echo "ВНИМАНИЕ: Полное уничтожение базы данных и дисков Docker..."
	docker compose down -v
	@echo "Запуск чистой базы данных..."
	docker compose up postgres_db -d

create-migration:
	@if [ -z "$(name)" ]; then \
		echo "Ошибка: нужно указать имя. Пример: make create-migration name=add_sessions"; \
		exit 1; \
	fi
	@mkdir -p $(MIGRATIONS_DIR)
	@NEXT_NUM=$$(printf "%06d" $$(($$(ls $(MIGRATIONS_DIR)/*.sql 2>/dev/null | wc -l) / 2 + 1))); \
	touch $(MIGRATIONS_DIR)/$${NEXT_NUM}_$(name).up.sql; \
	touch $(MIGRATIONS_DIR)/$${NEXT_NUM}_$(name).down.sql; \
	echo "[SUCCESS] Созданы файлы миграций для: $(name)"

db-migrate-up:
	@echo "Накатываем миграции..."
	docker run --rm --network host -v $(PWD)/migrations:/migrations migrate/migrate \
		-path=/migrations -database "$(DB_URL_LOCAL)" up

db-migrate-down:
	@echo "Откатываем ВСЕ миграции назад..."
	docker run --rm --network host -v $(PWD)/migrations:/migrations migrate/migrate \
		-path=/migrations -database "$(DB_URL_LOCAL)" down -all

gen-hash:
	@go run ./cmd/utils/hash/main.go -pass="$(pass)"

# ==============================================================================
# СБОРКА НАТИВНОГО БИНАРНИКА
# ==============================================================================

build:
	@echo "Компиляция приложения в $(BUILD_DIR)/$(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(APP_MAIN)
	@echo "[SUCCESS] Сборка завершена успешно!"

run: build
	@echo "Запуск скомпилированного приложения $(BINARY_NAME)..."
	@$(BUILD_DIR)/$(BINARY_NAME)

clean:
	@echo "Очистка папки сборки..."
	@rm -rf $(BUILD_DIR)
	@echo "[SUCCESS] Папка очищена."