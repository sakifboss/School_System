package result

import "time"

type Result struct {
	ID          int64     `json:"id"`
	StudentID   int64     `json:"student_id"`
	StudentName string    `json:"student_name,omitempty"`
	ExamID      int64     `json:"exam_id"`
	ExamName    string    `json:"exam_name,omitempty"`
	SubjectID   int64     `json:"subject_id"`
	SubjectName string    `json:"subject_name,omitempty"`
	Marks       float64   `json:"marks"`
	Grade       string    `json:"grade"`
	CreatedAt   time.Time `json:"created_at"`
}

type input struct {
	StudentID int64   `json:"student_id"`
	ExamID    int64   `json:"exam_id"`
	SubjectID int64   `json:"subject_id"`
	Marks     float64 `json:"marks"`
}
