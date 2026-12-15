package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"mai-crawler/internal/db"
	"net/http"
)

// RegisterRoutes настраивает роутер со всеми правилами страниц и принимает queries для работы с БД
func RegisterRoutes(mux *http.ServeMux, queries *db.Queries) {
	// 1. Проверка здоровья (Healthcheck)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("OK")); err != nil {
			slog.Error("ошибка записи ответа health", slog.String("error", err.Error()))
		}
	})

	// 2. МОК-ЭНДПОИНТ ДЛЯ КРАУЛЕРА: имитирует внешний сервер МАИ и отдает JSON расписание
	mux.HandleFunc("GET /mock/schedule/{group}", func(w http.ResponseWriter, r *http.Request) {
		groupName := r.PathValue("group")
		w.Header().Set("Content-Type", "application/json")

		// Отдаем валидный JSON под нашу структуру ScheduleResponse
		mockData := ScheduleResponse{
			Group: groupName,
			Lessons: []Lesson{
				{
					Subject: "Математический анализ",
					Time:    "2026-09-01T09:00:00+03:00",
					Room:    "ГУК-314",
					Type:    "лекция",
					Teacher: "Иванов И.И.",
				},
				{
					Subject: "Физика",
					Time:    "2026-09-01T10:45:00+03:00",
					Room:    "А-210",
					Type:    "семинар",
					Teacher: "Петров П.П.",
				},
			},
		}

		if err := json.NewEncoder(w).Encode(mockData); err != nil {
			slog.Error("ошибка кодирования mock json", slog.String("error", err.Error()))
		}
	})
	// 3. НАСТОЯЩИЙ ЭНДПОИНТ: читает расписание группы из PostgreSQL через sqlc
	mux.HandleFunc("GET /api/v1/schedule/{group}", func(w http.ResponseWriter, r *http.Request) {
		groupName := r.PathValue("group")
		w.Header().Set("Content-Type", "application/json")

		lessons, err := queries.GetScheduleByGroupName(r.Context(), groupName)
		if err != nil {
			slog.Error("ошибка получения расписания из БД", slog.String("group", groupName), slog.String("error", err.Error()))
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if len(lessons) == 0 {
			http.Error(w, "Group not found", http.StatusNotFound)
			return
		}

		if err := json.NewEncoder(w).Encode(lessons); err != nil {
			slog.Error("ошибка кодирования JSON расписания", slog.String("error", err.Error()))
		}
	})
	// 4. ТЕСТОВЫЙ ЭНДПОИНТ ДЛЯ ПРОВЕРКИ ПАНИКИ:
	// Он специально взрывает сервер, пытаясь разыменовать nil-указатель!
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		var nilPointer *int
		*nilPointer = 42
	})

	// 5. ЭНДПОИНТ КАЛЕНДАРЯ: отдает расписание в формате .ics для iPhone/Android
	mux.HandleFunc("GET /api/v1/schedule/{group}/calendar.ics", func(w http.ResponseWriter, r *http.Request) {
		groupName := r.PathValue("group")

		lessons, err := queries.GetScheduleByGroupName(r.Context(), groupName)
		if err != nil {
			slog.Error("ошибка получения расписания для .ics", slog.String("group", groupName), slog.String("error", err.Error()))
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if len(lessons) == 0 {
			http.Error(w, "Group not found", http.StatusNotFound)
			return
		}

		// Вызываем нашу функцию из calendar.go
		icalData := GenerateICalendar(groupName, lessons)

		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="schedule-%s.ics"`, groupName))
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write([]byte(icalData)); err != nil {
			slog.Error("ошибка записи .ics ответа", slog.String("error", err.Error()))
		}
	})

}
