package notice

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository { return &Repository{database: database} }

func (repository *Repository) Create(ctx context.Context, values input) (Notice, error) {
	var notice Notice
	err := repository.database.QueryRow(ctx, `
		INSERT INTO notices (title, content) VALUES ($1, $2)
		RETURNING id, title, content, created_at
	`, values.Title, values.Content).Scan(&notice.ID, &notice.Title, &notice.Content, &notice.CreatedAt)
	return notice, err
}

func (repository *Repository) List(ctx context.Context, search string, limit, offset int) ([]Notice, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM notices
		WHERE ($1::TEXT = '' OR title ILIKE $1 ESCAPE '\' OR content ILIKE $1 ESCAPE '\')
	`, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, title, content, created_at FROM notices
		WHERE ($1::TEXT = '' OR title ILIKE $1 ESCAPE '\' OR content ILIKE $1 ESCAPE '\')
		ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3
	`, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	notices := make([]Notice, 0)
	for rows.Next() {
		var notice Notice
		if err := rows.Scan(&notice.ID, &notice.Title, &notice.Content, &notice.CreatedAt); err != nil {
			return nil, 0, err
		}
		notices = append(notices, notice)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return notices, total, nil
}

func (repository *Repository) Get(ctx context.Context, id int64) (Notice, error) {
	var notice Notice
	err := repository.database.QueryRow(ctx, `
		SELECT id, title, content, created_at FROM notices WHERE id = $1
	`, id).Scan(&notice.ID, &notice.Title, &notice.Content, &notice.CreatedAt)
	return notice, err
}
