package main

type Lesson struct {
	Subject string `json:"subject"`
	Time    string `json:"time"`
	Room    string `json:"room"` // Аудитория (например "ГУК 314")
	Type    string `json:"type"`
	Teacher string `json:"teacher,omitempty"`
}

type ScheduleResponse struct {
	Group   string   `json:"group"`
	Lessons []Lesson `json:"lessons"`
}
