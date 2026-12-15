package main

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

func BuildMAIScheduleURL(group string) string {
	group = strings.TrimSpace(group)
	hash := md5.Sum([]byte(group))

	return fmt.Sprintf(
		"https://public.mai.ru/schedule/data/%x.json",
		hash,
	)
}

type MAIDay struct {
	Day   string                          `json:"day"`
	Pairs map[string]map[string]MAILesson `json:"pairs"`
}

type MAILesson struct {
	TimeStart string            `json:"time_start"`
	TimeEnd   string            `json:"time_end"`
	Lector    map[string]string `json:"lector"`
	Type      map[string]int    `json:"type"`
	Room      map[string]string `json:"room"`
}

func ParseMAISchedule(data []byte) (*ScheduleResponse, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("разбор JSON расписания: %w", err)
	}

	var group string
	if err := json.Unmarshal(raw["group"], &group); err != nil {
		return nil, fmt.Errorf("разбор названия группы: %w", err)
	}

	group = strings.TrimSpace(group)
	if group == "" {
		return nil, fmt.Errorf("в расписании пустое название группы")
	}

	result := &ScheduleResponse{
		Group:   group,
		Lessons: make([]Lesson, 0),
	}

	moscow := time.FixedZone("MSK", 3*60*60)

	for date, value := range raw {
		if date == "group" {
			continue
		}

		var day MAIDay
		if err := json.Unmarshal(value, &day); err != nil {
			return nil, fmt.Errorf("разбор дня %s: %w", date, err)
		}
		if day.Pairs == nil {
			return nil, fmt.Errorf("в расписании за %s отсутствует pairs", date)
		}

		for _, subjects := range day.Pairs {
			for subject, lesson := range subjects {
				start, err := time.ParseInLocation(
					"02.01.2006 15:04:05",
					date+" "+lesson.TimeStart,
					moscow,
				)
				if err != nil {
					return nil, fmt.Errorf(
						"время занятия %q за %s: %w",
						subject,
						date,
						err,
					)
				}

				types := make([]string, 0, len(lesson.Type))
				for lessonType := range lesson.Type {
					types = append(types, lessonType)
				}
				sort.Strings(types)

				result.Lessons = append(result.Lessons, Lesson{
					Subject: subject,
					Time:    start.Format(time.RFC3339),
					Teacher: joinMAIValues(lesson.Lector),
					Room:    joinMAIValues(lesson.Room),
					Type:    strings.Join(types, ", "),
				})
			}
		}
	}

	sort.SliceStable(result.Lessons, func(i, j int) bool {
		left := result.Lessons[i]
		right := result.Lessons[j]

		if left.Time != right.Time {
			return left.Time < right.Time
		}
		if left.Subject != right.Subject {
			return left.Subject < right.Subject
		}
		if left.Type != right.Type {
			return left.Type < right.Type
		}
		if left.Room != right.Room {
			return left.Room < right.Room
		}
		return left.Teacher < right.Teacher
	})

	return result, nil
}

func joinMAIValues(values map[string]string) string {
	items := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			items = append(items, value)
		}
	}

	sort.Strings(items)
	return strings.Join(items, ", ")
}
