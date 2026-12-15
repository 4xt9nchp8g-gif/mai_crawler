package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"mai-crawler/internal/db"
)

func getEnvInt(key string, fallback int) int {
	valStr := os.Getenv(key)
	if valStr == "" {
		return fallback
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		slog.Warn("некорректное значение переменной окружения, беру дефолт", "key", key, "val", valStr)
		return fallback
	}
	return val
}

func main() {
	InitLogger()
	workers := getEnvInt("APP_WORKERS", 5)
	timeoutSec := getEnvInt("APP_TIMEOUT", 10)
	writeTimeout := time.Duration(timeoutSec) * time.Second
	slog.Info("Загружена конфигурация из окружения", "workers", workers, "write_timeout", writeTimeout)
	portFlag := flag.String("port", ":8080", "порт для HTTP-сервера")
	flag.Parse()

	// Перехватчик сигналов Ctrl+C для мягкой остановки сервера
	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		slog.Error("переменная DATABASE_URL не задана")
		os.Exit(1)
	}
	pool, err := NewDBPool(rootCtx, dbURL)
	if err != nil {
		slog.Error("ошибка подключения к БД", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("успешное подключение к PostgreSQL")

	// Создаем sqlc-клиент для работы с базой
	queries := db.New(pool)

	// Создаем роутер и передаем в него queries
	mux := http.NewServeMux()
	RegisterRoutes(mux, queries)

	wrappedHandler := RecoveryMiddleware(LoggingMiddleware(mux))

	server := &http.Server{
		Addr:         *portFlag,
		Handler:      wrappedHandler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: writeTimeout,
		IdleTimeout:  120 * time.Second,
	}

	// Запускаем сервер в фоновой горутине
	go func() {
		slog.Info("HTTP сервер успешно запущен", slog.String("addr", *portFlag))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("сервер упал с ошибкой", slog.String("error", err.Error()))
		}
	}()

	// Запускаем краулер в фоне сразу после старта сервера
	go func() {
		slog.Info("Запуск краулера расписания МАИ")
		if err := RunCrawler(rootCtx, pool, queries, workers); err != nil {
			slog.Error("краулер завершился с ошибкой", slog.String("error", err.Error()))
		}
	}()

	// Ждем нажатия Ctrl+C
	<-rootCtx.Done()
	slog.Warn("получен сигнал остановки: выключаем систему...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("ошибка при принудительной остановке сервера", slog.String("error", err.Error()))
	} else {
		slog.Info("HTTP сервер чисто и безопасно остановлен")
	}
}
