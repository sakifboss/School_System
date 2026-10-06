package exam

import "time"

type Exam struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	ClassID   int64     `json:"class_id"`
	ClassName string    `json:"class_name,omitempty"`
	ExamDate  string    `json:"exam_date"`
	CreatedAt time.Time `json:"created_at"`
}

type input struct {
	Name     string `json:"name"`
	ClassID  int64  `json:"class_id"`
	ExamDate string `json:"exam_date"`
}
