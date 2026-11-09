package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Единица работы для краулера
type Task struct {
	Group string
	URL   string
}

// Результаты конкретного воркера
type Result struct {
	Group    string
	Schedule *ScheduleResponse
	WorkerID int
}

// worker теперь возвращает error для errgroup!
func worker(
	ctx context.Context,
	id int,
	tasks <-chan Task,
	results chan<- Result,
	stats *Stats,
	sem chan struct{}, // Семафор для ограничения одновременных сетевых запросов
	client *http.Client,
) error {
	for {
		select {
		case <-ctx.Done():
			// Контекст отменили (например, другой воркер упал с ошибкой)
			return ctx.Err()

		case task, ok := <-tasks:
			if !ok {
				// Задачи в канале кончились — штатный выход
				return nil
			}

			// 1. ЗАХВАТ СЕМАФОРА (не больше N сетевых запросов одновременно)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case sem <- struct{}{}:
			}

			slog.Info("воркер взял задачу",
				slog.Int("worker_id", id),
				slog.String("group", task.Group),
			)
			stats.IncTotal()
			startTime := time.Now()

			schedule, err := FetchAndDecodeSchedule(ctx, client, task.URL, 2<<20)
			<-sem
			duration := time.Since(startTime)
			if err != nil {
				stats.IncFailed()
				slog.Error("ошибка при загрузке расписания",
					slog.Int("worker_id", id),
					slog.String("group", task.Group),
					slog.String("error", err.Error()),
					slog.Duration("duration_ms", duration),
				)
			} else {
				res := Result{
					Group:    task.Group,
					Schedule: schedule,
					WorkerID: id,
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case results <- res:
				}
			}
		}
	}
}
