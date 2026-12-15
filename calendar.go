package main

import (
	"fmt"
	"strings"
	"time"

	"mai-crawler/internal/db"
)

// GenerateICalendar собирает из списка пар обычный текст в стандарте .ics
func GenerateICalendar(groupName string, lessons []db.Lesson) string {
	// strings.Builder — это эффективный "блокнот" для склейки текста в памяти
	var sb strings.Builder

	// ВАЖНО: Шапка .ics файла. Без этих строк календарь на телефоне просто не откроет файл.
	sb.WriteString("BEGIN:VCALENDAR\r\n")
	sb.WriteString("VERSION:2.0\r\n")
	sb.WriteString("PRODID:-//MAI Schedule Crawler//EN\r\n")
	sb.WriteString(fmt.Sprintf("X-WR-CALNAME:Расписание %s\r\n", groupName))
	sb.WriteString("CALSCALE:GREGORIAN\r\n")

	// Пробегаемся по каждой паре из базы и превращаем её в событие (VEVENT)
	for _, l := range lessons {
		// ВАЖНО: Стандарт .ics требует время строго в формате UTC с буквой "Z" на конце (например: 20260901T090000Z)
		startTime := l.StartTime.Time.UTC().Format("20060102T150405Z")
		// Допустим, каждая пара длится ровно 90 минут
		endTime := l.StartTime.Time.UTC().Add(90 * time.Minute).Format("20060102T150405Z")

		// Начало одного конкретного занятия в календаре
		sb.WriteString("BEGIN:VEVENT\r\n")
		// Уникальный ID события, чтобы телефон понимал, какое именно это занятие
		sb.WriteString(fmt.Sprintf("UID:lesson-%d@mai-crawler\r\n", l.ID))
		// Когда этот файл был сгенерирован
		sb.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", time.Now().UTC().Format("20060102T150405Z")))

		// Точное время старта и конца пары
		sb.WriteString(fmt.Sprintf("DTSTART:%s\r\n", startTime))
		sb.WriteString(fmt.Sprintf("DTEND:%s\r\n", endTime))

		// 1. Название предмета (обязательное поле SUMMARY)
		sb.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", l.Title))

		if l.Room.Valid && l.Room.String != "" {
			sb.WriteString(fmt.Sprintf("LOCATION:%s\r\n", l.Room.String))
		}
		// Конец одного конкретного занятия
		sb.WriteString("END:VEVENT\r\n")
	}

	// Конец всего календаря
	sb.WriteString("END:VCALENDAR\r\n")
	return sb.String()
}
