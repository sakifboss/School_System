package notice

import "time"

type Notice struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type input struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}
