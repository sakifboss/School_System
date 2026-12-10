package fee

import "time"

type Fee struct {
	ID            int64     `json:"id"`
	StudentID     int64     `json:"student_id"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"`
	PaymentDate   string    `json:"payment_date,omitempty"`
	DueDate       string    `json:"due_date,omitempty"`
	PaymentMethod string    `json:"payment_method"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type createInput struct {
	StudentID     int64   `json:"student_id"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	PaymentDate   string  `json:"payment_date"`
	DueDate       string  `json:"due_date"`
	PaymentMethod string  `json:"payment_method"`
	Description   string  `json:"description"`
}

type updateInput struct {
	Status        string `json:"status"`
	PaymentDate   string `json:"payment_date"`
	PaymentMethod string `json:"payment_method"`
}
