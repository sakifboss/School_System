package dashboard

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository {
	return &Repository{database: database}
}

func (repository *Repository) AdminSummary(ctx context.Context) (Summary, error) {
	var summary Summary
	err := repository.database.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM students WHERE deleted_at IS NULL),
			(SELECT COUNT(*) FROM teachers WHERE deleted_at IS NULL),
			(SELECT COUNT(*) FROM classes),
			(SELECT COUNT(*) FROM subjects),
			(SELECT COUNT(*) FROM fees WHERE status = 'UNPAID'),
			(SELECT COALESCE(SUM(amount), 0) FROM fees WHERE status = 'UNPAID')
	`).Scan(
		&summary.TotalStudents,
		&summary.TotalTeachers,
		&summary.TotalClasses,
		&summary.TotalSubjects,
		&summary.PendingFeeCount,
		&summary.PendingFeeAmount,
	)
	if err != nil {
		return Summary{}, err
	}

	rows, err := repository.database.Query(ctx, `
		SELECT id, title, created_at
		FROM notices
		ORDER BY created_at DESC, id DESC
		LIMIT 5
	`)
	if err != nil {
		return Summary{}, err
	}
	defer rows.Close()

	summary.RecentNotices = make([]Notice, 0)
	for rows.Next() {
		var notice Notice
		if err := rows.Scan(&notice.ID, &notice.Title, &notice.CreatedAt); err != nil {
			return Summary{}, err
		}
		summary.RecentNotices = append(summary.RecentNotices, notice)
	}
	if err := rows.Err(); err != nil {
		return Summary{}, err
	}
	return summary, nil
}
