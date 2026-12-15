package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

// NewSafeClient настраивает клиент с пулом сокетов и жестким таймаутом
func NewSafeClient() (*http.Client, error) {
	data, err := os.ReadFile("certs/Russian_Trusted_CA.pem")
	if err != nil {
		return nil, fmt.Errorf("чтение сертификата МАИ: %w", err)
	}

	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("загрузка системных сертификатов: %w", err)
	}

	rootAdded := false

	for len(data) > 0 {
		block, rest := pem.Decode(data)
		if block == nil {
			break
		}
		data = rest

		if block.Type != "CERTIFICATE" {
			continue
		}

		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("разбор сертификата: %w", err)
		}

		// В файле есть и промежуточный сертификат.
		// Добавляем в доверенные только ожидаемый корневой.
		if cert.Subject.CommonName != "Russian Trusted Root CA" {
			continue
		}
		if !cert.IsCA {
			continue
		}
		if err := cert.CheckSignatureFrom(cert); err != nil {
			return nil, fmt.Errorf("самоподпись корневого сертификата: %w", err)
		}

		roots.AddCert(cert)
		rootAdded = true
	}

	if !rootAdded {
		return nil, fmt.Errorf("Russian Trusted Root CA не найден в PEM-файле")
	}

	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 2 * time.Second,
		TLSClientConfig: &tls.Config{
			RootCAs:    roots,
			MinVersion: tls.VersionTLS12,
		},
	}

	return &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}, nil
}

func ReadLinesFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл %s : %w", path, err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Warn("ошибка закрытия файла", slog.String("error", err.Error()))
		}
	}()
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
	return lines, nil
}

func FetchAndDecodeSchedule(
	ctx context.Context,
	client *http.Client,
	url string,
	maxBytes int64,
) (*ScheduleResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("создание запроса: %w", err)
	}

	req.Header.Set("User-Agent", "MAI-Crawler/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("загрузка расписания: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Warn("закрытие ответа", "error", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("МАИ вернул HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("чтение расписания: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("расписание превышает лимит %d байт", maxBytes)
	}

	return ParseMAISchedule(data)
}
