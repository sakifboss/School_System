package dashboard

import "time"

type Summary struct {
	TotalStudents    int64    `json:"total_students"`
	TotalTeachers    int64    `json:"total_teachers"`
	TotalClasses     int64    `json:"total_classes"`
	TotalSubjects    int64    `json:"total_subjects"`
	PendingFeeCount  int64    `json:"pending_fee_count"`
	PendingFeeAmount float64  `json:"pending_fee_amount"`
	RecentNotices    []Notice `json:"recent_notices"`
}

type Notice struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}
