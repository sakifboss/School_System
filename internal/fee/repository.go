package fee

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository {
	return &Repository{database: database}
}

func (repository *Repository) Create(ctx context.Context, values createInput, paymentDate *time.Time) (Fee, error) {
	var fee Fee
	err := repository.database.QueryRow(ctx, `
		INSERT INTO fees (student_id, amount, status, payment_date, description)
		VALUES (
			$1, $2, $3,
			CASE WHEN $4 THEN $5::DATE ELSE NULL END,
			$6
		)
		RETURNING id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
	`, values.StudentID, values.Amount, values.Status, values.Status == "PAID", paymentDate, values.Description).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	if err != nil {
		return Fee{}, mapDatabaseError(err)
	}
	return fee, nil
}

func (repository *Repository) List(ctx context.Context, studentID *int64, status, search string, limit, offset int) ([]Fee, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM fees
		WHERE ($1::BIGINT IS NULL OR student_id = $1)
			AND ($2::TEXT = '' OR status = $2)
			AND ($3::TEXT = '' OR description ILIKE $3 ESCAPE '\')
	`, studentID, status, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
		FROM fees
		WHERE ($1::BIGINT IS NULL OR student_id = $1)
			AND ($2::TEXT = '' OR status = $2)
			AND ($3::TEXT = '' OR description ILIKE $3 ESCAPE '\')
		ORDER BY created_at DESC, id DESC
		LIMIT $4 OFFSET $5
	`, studentID, status, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	fees := make([]Fee, 0)
	for rows.Next() {
		var fee Fee
		if err := scanFee(rows, &fee); err != nil {
			return nil, 0, err
		}
		fees = append(fees, fee)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return fees, total, nil
}

func (repository *Repository) ListForStudentUser(ctx context.Context, userID int64, search string, limit, offset int) ([]Fee, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM fees f
		JOIN students s ON s.id = f.student_id
		WHERE s.user_id = $1 AND s.deleted_at IS NULL
			AND ($2::TEXT = '' OR f.description ILIKE $2 ESCAPE '\')
	`, userID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT f.id, f.student_id, f.amount, f.status,
			COALESCE(TO_CHAR(f.payment_date, 'YYYY-MM-DD'), ''), f.description, f.created_at, f.updated_at
		FROM fees f
		JOIN students s ON s.id = f.student_id
		WHERE s.user_id = $1 AND s.deleted_at IS NULL
			AND ($2::TEXT = '' OR f.description ILIKE $2 ESCAPE '\')
		ORDER BY f.created_at DESC, f.id DESC
		LIMIT $3 OFFSET $4
	`, userID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	fees := make([]Fee, 0)
	for rows.Next() {
		var fee Fee
		if err := scanFee(rows, &fee); err != nil {
			return nil, 0, err
		}
		fees = append(fees, fee)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return fees, total, nil
}

func (repository *Repository) Get(ctx context.Context, id int64) (Fee, error) {
	var fee Fee
	err := repository.database.QueryRow(ctx, `
		SELECT id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
		FROM fees WHERE id = $1
	`, id).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	return fee, err
}

func (repository *Repository) UpdateStatus(ctx context.Context, id int64, status string, paymentDate *time.Time) (Fee, error) {
	var fee Fee
	err := repository.database.QueryRow(ctx, `
		UPDATE fees SET
			status = $2,
			payment_date = CASE WHEN $3 THEN $4::DATE ELSE NULL END,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
	`, id, status, status == "PAID", paymentDate).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	return fee, err
}

func scanFee(row interface{ Scan(dest ...any) error }, fee *Fee) error {
	return row.Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
}

func mapDatabaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23503" {
		return errInvalidStudent
	}
	return err
}

var (
	errInvalidStudent = errors.New("student_id does not refer to an existing student")
)
