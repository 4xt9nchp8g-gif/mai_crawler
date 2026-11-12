package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"
)

func main() {
	InitLogger()
	workersFlag := flag.Int("workers", 4, "кол-во параллельных воркеров")
	fileFlag := flag.String("file", "groups.txt", "путь к файлу со списком групп")
	flag.Parse()
	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	tasks := make(chan Task, 50)
	results := make(chan Result, 50)
	stats := &Stats{}
	client := NewSafeClient()
	groups, err := ReadLinesFromFile(*fileFlag)
	if err != nil {
		slog.Error("критическая ошибка чтения groups.txt", slog.String("error", err.Error()))
		return
	}
	slog.Info("группы успешно загружены из файла", slog.Int("count", len(groups)))

	// Семафор: максимум 3 одновременных обращения к сети
	sem := make(chan struct{}, 3)

	// Создаем errgroup с корневым контекстом
	g, ctx := errgroup.WithContext(rootCtx)

	// 1. ЗАПУСК ВОРКЕРОВ через errgroup
	for i := 1; i <= *workersFlag; i++ {
		workerID := i
		g.Go(func() error {
			return worker(ctx, workerID, tasks, results, stats, sem, client)
		})
	}

	// 2. ДИСПЕТЧЕР С RATE LIMITER (5 RPS = 1 задача в 200 мс)
	go func() {
		limiter := time.NewTicker(200 * time.Millisecond)
		defer limiter.Stop()
		defer close(tasks) // Когда все задачи отправлены — закрываем входной канал

		for _, group := range groups {
			url := fmt.Sprintf("https://httpbin.org/get?group=%s", group)
			task := Task{
				Group: group,
				URL:   url,
			}
			// Ждем тика ограничения скорости (200 мс) или отмены контекста
			select {
			case <-ctx.Done():
				slog.Warn("получен сигнал остановки: диспетчер перестал слать задачи")
				return
			case <-limiter.C:
				tasks <- task
			}
		}
	}()

	// 3. ФОНОВАЯ ВЫЧИТКА РЕЗУЛЬТАТОВ (чтобы буфер results не забивался)
	doneReading := make(chan struct{})
	go func() {
		defer close(doneReading)
		for res := range results {
			slog.Info("расписание группы успешно получено",
				slog.String("group", res.Group),
				slog.Int("worker_id", res.WorkerID),
			)
		}
	}()

	// 4. ОЖИДАНИЕ ЗАВЕРШЕНИЯ ВОРКЕРОВ
	// g.Wait() вернет первую ошибку, из-за которой отменился контекст
	if err := g.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("Краулер завершился аварийно", slog.String("error", err.Error()))
	} else {
		slog.Info("краулер успешно выполнил все задачи")
	}

	// Закрываем results и ждем окончания вычитки
	close(results)
	<-doneReading

	total, failed := stats.GetMetrics()
	slog.Info("итоговый отчет",
		slog.Int64("total_tasks", total),
		slog.Int64("failed_tasks", failed),
	)
}
