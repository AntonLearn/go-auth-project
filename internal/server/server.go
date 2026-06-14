// Package server реализует сетевой слой инфраструктуры приложения.
// Он инкапсулирует стандартный http.Server, настраивает безопасные сетевые
// тайм-ауты (Read, Write, Idle) и предоставляет унифицированные методы
// для управления жизненным циклом слушателя (запуск, плавный и принудительный останов).
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/antonlearn/go-auth-project/internal/config"
	"github.com/antonlearn/go-auth-project/pkg/logger"
)

// Server инкапсулирует http.Server и системный логгер.
type Server struct {
	httpServer *http.Server
	log        logger.Interface
}

// NewServer конструирует и калибрует экземпляр сетевого сервера.
func NewServer(cfg *config.Config, handler http.Handler, log logger.Interface) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:         cfg.ServerPort,
			Handler:      handler,
			ReadTimeout:  10 * time.Second, // Время на чтение тела запроса
			WriteTimeout: 10 * time.Second, // Время на запись ответа
			IdleTimeout:  30 * time.Second, // Время удержания открытого соединения
		},
		log: log,
	}
}

// Start запускает слушатель сервера в блокирующем режиме.
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown мягко останавливает сервер, давая активным запросам время на завершение.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Close принудительно обрывает все сетевые соединения.
func (s *Server) Close() error {
	return s.httpServer.Close()
}
