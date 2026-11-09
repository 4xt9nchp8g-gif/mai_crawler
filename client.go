package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// NewSafeClient настраивает клиент с пулом сокетов и жестким таймаутом
func NewSafeClient() *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        100,              // Всего до 100 открытых сокетов в пуле
		MaxIdleConnsPerHost: 20,               // К одному хосту до 20 сокетов (лечим дефолт Go = 2)
		IdleConnTimeout:     90 * time.Second, // Сокет без дела закрывается через 90 сек
		TLSHandshakeTimeout: 2 * time.Second,  // Предохранитель зависания шифрования
	}

	return &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second, // ЖЕСТКИЙ ЛИМИТ: если сервер не ответил за 5 сек — обрыв!
	}
}

func ReadLinesFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Не удалось открыть файл %s : %w", path, err)
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при сканировании файла: %w", err)
	}
	return lines, err
}

func FetchAndDecodeSchedule(ctx context.Context, client *http.Client, url string, maxBytes int64) (*ScheduleResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %w", err)
	}
	req.Header.Set("User-Agent", "MAI-Crawler/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("сетевой сбой: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("сервер вернул статус: %d", resp.StatusCode)
	}
	limitedStream := io.LimitReader(resp.Body, maxBytes)
	var schedule ScheduleResponse
	err = json.NewDecoder(limitedStream).Decode(&schedule)
	if err != nil {
		return nil, fmt.Errorf("Ошибка декодирования JSON: %w", err)
	}
	return &schedule, nil
}
