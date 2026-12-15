package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"mai-crawler/internal/db"
)

func SaveSchedule(
	ctx context.Context,
	pool *pgxpool.Pool,
	queries *db.Queries,
	res Result,
) error {
	if res.Schedule == nil {
		return fmt.Errorf("пустое расписание группы %q", res.Group)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("начало транзакции: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := queries.WithTx(tx)

	group, err := qtx.CreateGroup(ctx, res.Group)
	if err != nil {
		return fmt.Errorf("создание группы %q: %w", res.Group, err)
	}

	for _, lesson := range res.Schedule.Lessons {
		startTime, err := time.Parse(time.RFC3339, lesson.Time)
		if err != nil {
			return fmt.Errorf(
				"время занятия %q: %w",
				lesson.Subject,
				err,
			)
		}

		err = qtx.InsertLesson(ctx, db.InsertLessonParams{
			GroupID: group.ID,
			Title:   lesson.Subject,
			Teacher: pgtype.Text{
				String: lesson.Teacher,
				Valid:  lesson.Teacher != "",
			},
			Room: pgtype.Text{
				String: lesson.Room,
				Valid:  lesson.Room != "",
			},
			StartTime: pgtype.Timestamptz{
				Time:  startTime,
				Valid: true,
			},
			TypeLesson: pgtype.Text{
				String: lesson.Type,
				Valid:  lesson.Type != "",
			},
		})
		if err != nil {
			return fmt.Errorf(
				"сохранение занятия %q: %w",
				lesson.Subject,
				err,
			)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("коммит расписания: %w", err)
	}

	return nil
}

func RunCrawler(
	ctx context.Context,
	pool *pgxpool.Pool,
	queries *db.Queries,
	numWorkers int,
) error {
	if numWorkers < 1 {
		return fmt.Errorf("количество воркеров должно быть больше нуля")
	}

	groups, err := ReadLinesFromFile("groups.txt")
	if err != nil {
		return fmt.Errorf("чтение groups.txt: %w", err)
	}
	if len(groups) == 0 {
		return fmt.Errorf("groups.txt не содержит групп")
	}

	tasks := make(chan Task, len(groups))
	results := make(chan Result, len(groups))
	sem := make(chan struct{}, 3)

	client, err := NewSafeClient()
	if err != nil {
		return fmt.Errorf("создание HTTP-клиента: %w", err)
	}
	defer client.CloseIdleConnections()

	stats := &Stats{}

	// Передаём воркерам URL реального расписания МАИ.
	for _, group := range groups {
		tasks <- Task{
			Group: group,
			URL:   BuildMAIScheduleURL(group),
		}
	}
	close(tasks)

	g, workerCtx := errgroup.WithContext(ctx)

	for i := 1; i <= numWorkers; i++ {
		workerID := i

		g.Go(func() error {
			return worker(
				workerCtx,
				workerID,
				tasks,
				results,
				stats,
				sem,
				client,
			)
		})
	}

	// Закрываем results только после завершения всех отправителей.
	workersDone := make(chan error, 1)
	go func() {
		workersDone <- g.Wait()
		close(results)
	}()

	savedCount := 0
	var firstSaveErr error

	for res := range results {
		if err := SaveSchedule(ctx, pool, queries, res); err != nil {
			slog.Error(
				"ошибка сохранения расписания",
				"group", res.Group,
				"error", err,
			)

			if firstSaveErr == nil {
				firstSaveErr = err
			}
			continue
		}

		savedCount++
	}

	workerErr := <-workersDone

	total, failed := stats.GetMetrics()
	slog.Info(
		"Краулер завершил работу",
		"saved_to_db", savedCount,
		"total_http", total,
		"failed_http", failed,
	)

	if workerErr != nil {
		return fmt.Errorf("работа воркеров: %w", workerErr)
	}
	if firstSaveErr != nil {
		return fmt.Errorf("сохранение расписаний: %w", firstSaveErr)
	}
	if failed > 0 {
		return fmt.Errorf("не удалось загрузить расписаний: %d", failed)
	}

	return nil
}
