package teacher

import "time"

type Teacher struct {
	ID            int64     `json:"id"`
	TeacherID     string    `json:"teacher_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	Subject       string    `json:"subject"`
	AccountLinked bool      `json:"account_linked"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TeacherAccount struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type linkAccountInput struct {
	UserID int64 `json:"user_id"`
}

type TeacherDashboard struct {
	Profile         Teacher         `json:"profile"`
	TotalStudents   int64           `json:"total_students"`
	TotalClasses    int64           `json:"total_classes"`
	AssignedClasses []AssignedClass `json:"assigned_classes"`
}

type AssignedClass struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Section      string `json:"section"`
	StudentCount int64  `json:"student_count"`
}

type input struct {
	TeacherID string `json:"teacher_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Subject   string `json:"subject"`
}
