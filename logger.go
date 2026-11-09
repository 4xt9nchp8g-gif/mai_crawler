package main

import (
	"log/slog"
	"os"
)

// InitLogger включает вывод структурированных JSON-логов на всю программу
func InitLogger() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo, // Показываем Info, Warn, Error (игнорируем Debug)
	})

	logger := slog.New(handler)
	slog.SetDefault(logger) // Делаем этот логер главным
}
