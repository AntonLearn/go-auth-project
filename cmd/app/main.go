// Package main является главной точкой входа в приложение.
// Он отвечает за инициализацию конфигурации, системного логгера,
// сборку всей архитектуры проекта через Dependency Injection (DI),
// запуск HTTP-сервера и корректное завершение работы (Graceful Shutdown)
// при получении системных сигналов от операционной системы.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/antonlearn/go-auth-project/internal/config"
	"github.com/antonlearn/go-auth-project/internal/handler"
	"github.com/antonlearn/go-auth-project/internal/repository"
	"github.com/antonlearn/go-auth-project/internal/server"
	"github.com/antonlearn/go-auth-project/internal/service"
	"github.com/antonlearn/go-auth-project/migrations"
	"github.com/antonlearn/go-auth-project/pkg/hash"
	"github.com/antonlearn/go-auth-project/pkg/logger"
)

const failExitCode = 1

func main() {
	if err := run(); err != nil {
		os.Exit(failExitCode)
	}
}

func run() (err error) {
	log.Println("[INIT] Запуск процесса инициализации приложения.")

	// 1. Чтение конфигурации среды
	log.Println("[INIT] Начало чтения конфигурации среды окружения.")
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Printf("[ERROR] Критическая ошибка: чтение конфигурации провалено: %v.", err)
		return fmt.Errorf("config initialization failed: %w", err)
	}
	log.Println("[INIT] Конфигурация среды успешно прочитана и валидирована.")

	// 2. Инициализация системного логгера
	log.Println("[INIT] Начало инициализации подсистемы логирования.")
	appLogger, err := logger.New(cfg.LogMode)
	if err != nil {
		log.Printf("[ERROR] Критический сбой: не удалось запустить системный логгер: %v.", err)
		return fmt.Errorf("logger initialization failed: %w", err)
	}

	// Безопасное закрытие дескриптора файла логгера при выходе
	defer func() {
		if closeErr := appLogger.Close(); closeErr != nil {
			log.Printf("[WARN] Не удалось штатно закрыть файл логов: %v.", closeErr)
			if err == nil {
				err = closeErr
			}
		}
	}()
	appLogger.Infof("[INIT] Системный логгер успешно инициализирован в режиме: %s.", cfg.LogMode)

	// 3. Сборка СУБД (Слой данных) -> передаем appLogger и вшитые миграции по DI
	appLogger.Info("[START] Начало подключения к СУБД PostgreSQL и проверки структуры таблиц.")
	userRepo, err := repository.NewPostgresUserRepository(cfg.DB.DSN(), appLogger, migrations.FS)
	if err != nil {
		appLogger.Errorf("[ERROR] Ошибка слоя данных: подключение или автомиграция PostgreSQL провалены: %v.", err)
		return fmt.Errorf("database initialization failed: %w", err)
	}
	appLogger.Info("[SUCCESS] База данных PostgreSQL успешно подключена, автомиграции выполнены.")

	// Безопасное закрытие ресурсов пула БД при выходе
	defer func() {
		appLogger.Info("[SHUTDOWN] Вызов defer: закрытие соединений с базой данных.")
		if closeErr := userRepo.Close(); closeErr != nil {
			appLogger.Errorf("[SHUTDOWN] Ошибка при закрытии пула соединений PostgreSQL: %v.", closeErr)
			if err == nil {
				err = closeErr
			}
		} else {
			appLogger.Info("[SHUTDOWN] Пул соединений PostgreSQL успешно закрыт.")
		}
	}()

	// 4. Подготовка утилит криптографии
	appLogger.Info("[START] Начало инициализации криптографического модуля Bcrypt.")
	hasher := hash.NewBcryptHasher()
	appLogger.Info("[SUCCESS] Криптографический модуль Bcrypt успешно готов к работе.")

	// 5. Сборка ядра бизнес-логики (Service layer)
	appLogger.Info("[START] Начало сборки сервисного слоя авторизации (AuthService) через DI.")
	authService := service.NewAuthService(userRepo, hasher, appLogger, cfg.AppSecret)
	appLogger.Info("[SUCCESS] Сервисный слой авторизации успешно собран.")

	// 6. Сборка API хендлеров (Transport layer)
	appLogger.Info("[START] Начало сборки транспортного слоя HTTP-хендлеров.")
	authHandler := handler.NewAuthHandler(authService, appLogger)
	appLogger.Info("[SUCCESS] Транспортный слой HTTP-хендлеров успешно собран.")

	// 7. Подключение и конфигурация маршрутизатора
	appLogger.Info("[START] Начало регистрации конечных точек (роутов) в HTTP-маршрутизаторе.")
	mux := http.NewServeMux()
	authHandler.RegisterRoutes(mux)
	appLogger.Info("[SUCCESS] Маршруты API успешно зарегистрированы в ServeMux.")

	// 8. Инициализация абстракции сервера
	appLogger.Info("[START] Начало конфигурирования сетевых тайм-аутов и параметров HTTP-сервера.")
	srv := server.NewServer(cfg, mux, appLogger)
	appLogger.Info("[SUCCESS] Настройки HTTP-сервера успешно применены.")

	appLogger.Infof("[SUCCESS] Вся архитектура успешно собрана через DI. Сервер готов к запуску на порту %s.", cfg.ServerPort)

	// Перехват системных сигналов завершения процесса для Graceful Shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	serverErrors := make(chan error, 1)

	// Запуск сетевого сервера асинхронно в отдельной горутине
	appLogger.Infof("[START] Запуск слушателя HTTP-сервера на порту %s.", cfg.ServerPort)
	go func() {
		if listenErr := srv.Start(); listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
			serverErrors <- listenErr
		}
	}()
	appLogger.Info("[SUCCESS] HTTP-сервер успешно запущен и переведен в режим ожидания входящих запросов.")

	// Блокировка основного потока до наступления события прерывания или рантайм-ошибки
	select {
	case listenErr := <-serverErrors:
		appLogger.Errorf("[ERROR] Сетевой сервер столкнулся с критической ошибкой во время работы: %v.", listenErr)
		return fmt.Errorf("http server runtime error: %w", listenErr)

	case <-ctx.Done():
		appLogger.Warn("[SHUTDOWN] Получен системный сигнал на выключение приложения от ОС. Инициирован Graceful Shutdown.")
		stop()
	}

	// Выделение строгого лимита времени (30 секунд) на доработку текущих соединений
	const shutdownTimeout = 30 * time.Second
	appLogger.Infof("[SHUTDOWN] Выделено %v на плавное завершение активных сетевых HTTP-сессий.", shutdownTimeout)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()

	if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
		appLogger.Errorf("[SHUTDOWN] Плавный останов (Shutdown) не уложился в тайм-аут и завершился ошибкой: %v.", shutdownErr)

		appLogger.Warn("[SHUTDOWN] Попытка жесткого форсированного закрытия сетевых сокетов.")
		if closeErr := srv.Close(); closeErr != nil {
			appLogger.Errorf("[SHUTDOWN] Принудительный разрыв сокетов (Close) завершился сбоем: %v.", closeErr)
		} else {
			appLogger.Warn("[SHUTDOWN] Сетевые сокеты закрыты принудительно.")
		}

		return fmt.Errorf("graceful shutdown timeout error: %w", shutdownErr)
	}

	appLogger.Info("[SHUTDOWN] Все входящие HTTP-запросы успешно обработаны. Сетевой сервер остановлен штатно.")
	appLogger.Info("[SHUTDOWN] Приложение завершило свою работу чисто, безопасно и без потери данных.")
	return nil
}
