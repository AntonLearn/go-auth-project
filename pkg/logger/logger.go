// Package logger предоставляет структурированную реализацию уровневого логирования.
// Он оборачивает примитивы стандартной библиотеки log для поддержки вывода
// в несколько потоков одновременно (файл, stdout или оба варианта).
package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

// Interface определяет изолированный контракт логирования, используемый
// на различных архитектурных слоях приложения.
type Interface interface {
	Info(v ...any)
	Infof(format string, v ...any)
	Warn(v ...any)
	Warnf(format string, v ...any)
	Error(v ...any)
	Errorf(format string, v ...any)
}

// Logger реализует контракт Interface, инкапсулируя отдельные экземпляры
// стандартных логгеров под конкретные уровни важности.
type Logger struct {
	infoLog  *log.Logger
	warnLog  *log.Logger
	errorLog *log.Logger
	file     *os.File
}

// New инициализирует и возвращает настроенный экземпляр Logger.
// В зависимости от режима ("File", "Stdout", "Both") он подготавливает потоки записи
// и создает уникальные файлы логов с отметкой времени.
func New(mode string) (*Logger, error) {
	var file *os.File
	var err error
	var writer io.Writer

	// Подготавливаем локальный файл логов, если режим требует сохранения данных на диск.
	if mode == "File" || mode == "Both" || mode == "" {
		logFileName := generateLocalFileName(".log")
		file, err = os.Create(logFileName)
		if err != nil {
			return nil, fmt.Errorf("failed to create log file %s: %w", logFileName, err)
		}
	}

	// Настраиваем целевые потоки вывода на основе конфигурации.
	switch mode {
	case "File":
		writer = file
	case "Stdout":
		writer = os.Stdout
	default: // Обрабатывает режим "Both" или конфигурации по умолчанию.
		if file != nil {
			writer = io.MultiWriter(file, os.Stdout)
		} else {
			writer = os.Stdout
		}
	}

	// Фиксируем дату, точное время и имя файла, откуда был вызван лог.
	flags := log.Ldate | log.Ltime | log.Lshortfile

	return &Logger{
		infoLog:  log.New(writer, "INFO:  ", flags),
		warnLog:  log.New(writer, "WARN:  ", flags),
		errorLog: log.New(writer, "ERROR: ", flags),
		file:     file,
	}, nil
}

// Close штатно закрывает дескриптор файла логов, если он был выделен при инициализации.
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Info записывает информационное сообщение, используя стандартное форматирование строк.
func (l *Logger) Info(v ...any) { l.infoLog.Println(v...) }

// Infof записывает отформатированное информационное сообщение по шаблону.
func (l *Logger) Infof(format string, v ...any) { l.infoLog.Printf(format, v...) }

// Warn записывает предупреждение, используя стандартное форматирование строк.
func (l *Logger) Warn(v ...any) { l.warnLog.Println(v...) }

// Warnf записывает отформатированное предупреждение по шаблону.
func (l *Logger) Warnf(format string, v ...any) { l.warnLog.Printf(format, v...) }

// Error записывает сообщение об ошибке, используя стандартное форматирование строк.
func (l *Logger) Error(v ...any) { l.errorLog.Println(v...) }

// Errorf записывает отформатированное сообщение об ошибке по шаблону.
func (l *Logger) Errorf(format string, v ...any) { l.errorLog.Printf(format, v...) }

// generateLocalFileName создает уникальное имя файла, включая в него
// текущую UTC-метку времени для исключения риска перезаписи логов.
func generateLocalFileName(ext string) string {
	timeStamp := time.Now().UTC().Format("2006-01-02_15-04-05")
	return "app_" + timeStamp + ext
}
