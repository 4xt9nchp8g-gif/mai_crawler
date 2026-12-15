package main

import (
	"log/slog"
	"net/http"
	"time"
)

// LoggingMiddleware замеряет длительность каждого входящего запроса
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// 1. Пропускаем запрос дальше в хендлер
		next.ServeHTTP(w, r)
		// 2. Хендлер отработал — пишем структурированный лог в JSON!
		slog.Info("Входящий HTTp запрос",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("duration_ms", time.Since(start)),
		)
	})
}

// RecoveryMiddleware ловит паники и не дает серверу упасть
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Надеваем парашют ДО прыжка в хендлер!
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("КРИТИЧЕСКАЯ ПАНИКА В ХЕНДЛЕРЕ ПЕРЕХВАЧЕНА!",
					slog.Any("panic", rec),
				)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
