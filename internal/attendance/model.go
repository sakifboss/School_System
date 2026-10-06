package attendance

import "time"

type Attendance struct {
	ID           int64     `json:"id"`
	StudentID    int64     `json:"student_id"`
	StudentName  string    `json:"student_name,omitempty"`
	AttendanceAt string    `json:"date"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type markRequest struct {
	StudentID int64  `json:"student_id"`
	Date      string `json:"date"`
	Status    string `json:"status"`
}
