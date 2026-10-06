package classroom

import "time"

type Class struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Section   string    `json:"section"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type input struct {
	Name    string `json:"name"`
	Section string `json:"section"`
}
