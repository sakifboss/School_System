package student

import "time"

type Student struct {
	ID            int64     `json:"id"`
	StudentID     string    `json:"student_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	DateOfBirth   string    `json:"date_of_birth,omitempty"`
	Gender        string    `json:"gender"`
	Address       string    `json:"address"`
	ClassID       int64     `json:"class_id,omitempty"`
	AccountLinked bool      `json:"account_linked"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type StudentAccount struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type linkAccountInput struct {
	UserID int64 `json:"user_id"`
}

type StudentDashboard struct {
	Profile              Student        `json:"profile"`
	AttendanceCount      int64          `json:"attendance_count"`
	PresentCount         int64          `json:"present_count"`
	AttendancePercentage float64        `json:"attendance_percentage"`
	RecentResults        []RecentResult `json:"recent_results"`
	RecentNotices        []RecentNotice `json:"recent_notices"`
}

type RecentResult struct {
	ExamName  string    `json:"exam_name"`
	Subject   string    `json:"subject"`
	Marks     float64   `json:"marks"`
	Grade     string    `json:"grade"`
	CreatedAt time.Time `json:"created_at"`
}

type RecentNotice struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type input struct {
	StudentID   string `json:"student_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	DateOfBirth string `json:"date_of_birth"`
	Gender      string `json:"gender"`
	Address     string `json:"address"`
	ClassID     *int64 `json:"class_id"`
}
