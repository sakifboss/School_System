package fee

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	database *pgxpool.Pool
	timezone string
}

func NewRepository(database *pgxpool.Pool, timezone string) *Repository {
	if timezone == "" {
		timezone = "Asia/Dhaka"
	}
	return &Repository{database: database, timezone: timezone}
}

func (repository *Repository) today() time.Time {
	location, err := time.LoadLocation(repository.timezone)
	if err != nil {
		location = time.Local
	}
	now := time.Now().In(location)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
}

func (repository *Repository) Create(ctx context.Context, values createInput, paymentDate, dueDate *time.Time) (Fee, error) {
	var fee Fee
	err := repository.database.QueryRow(ctx, `
		INSERT INTO fees (student_id, amount, status, payment_date, due_date, payment_method, description)
		VALUES (
			$1, $2, $3,
			CASE WHEN $4 THEN $5::DATE ELSE NULL END,
			CASE WHEN $6 THEN $7::DATE ELSE NULL END,
			$8, $9
		)
		RETURNING id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''),
			payment_method, description, created_at, updated_at
	`, values.StudentID, values.Amount, values.Status,
		values.Status == "PAID", paymentDate,
		dueDate != nil, dueDate,
		values.PaymentMethod, values.Description).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.DueDate, &fee.PaymentMethod, &fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	if err != nil {
		return Fee{}, mapDatabaseError(err)
	}
	return fee, nil
}

func (repository *Repository) List(ctx context.Context, studentID *int64, status, search string, overdueOnly bool, limit, offset int) ([]Fee, int64, error) {
	overdueBefore := time.Time{}
	if overdueOnly {
		overdueBefore = repository.today()
	}
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM fees
		WHERE ($1::BIGINT IS NULL OR student_id = $1)
			AND ($2::TEXT = '' OR status = $2)
			AND ($3::TEXT = '' OR description ILIKE $3 ESCAPE '\')
			AND ($4::BOOLEAN = FALSE OR (status = 'UNPAID' AND due_date < $5::DATE))
	`, studentID, status, search, overdueOnly, overdueBefore).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''),
			payment_method, description, created_at, updated_at
		FROM fees
		WHERE ($1::BIGINT IS NULL OR student_id = $1)
			AND ($2::TEXT = '' OR status = $2)
			AND ($3::TEXT = '' OR description ILIKE $3 ESCAPE '\')
			AND ($4::BOOLEAN = FALSE OR (status = 'UNPAID' AND due_date < $5::DATE))
		ORDER BY due_date NULLS LAST, created_at DESC, id DESC
		LIMIT $6 OFFSET $7
	`, studentID, status, search, overdueOnly, overdueBefore, limit, offset)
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
			COALESCE(TO_CHAR(f.payment_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(f.due_date, 'YYYY-MM-DD'), ''),
			f.payment_method, f.description, f.created_at, f.updated_at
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
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''),
			payment_method, description, created_at, updated_at
		FROM fees WHERE id = $1
	`, id).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.DueDate, &fee.PaymentMethod, &fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	return fee, err
}

func (repository *Repository) UpdateStatus(ctx context.Context, id int64, status string, paymentDate *time.Time, paymentMethod string) (Fee, error) {
	var fee Fee
	if status != "PAID" {
		paymentMethod = ""
	}
	err := repository.database.QueryRow(ctx, `
		UPDATE fees SET
			status = $2,
			payment_date = CASE WHEN $3 THEN $4::DATE ELSE NULL END,
			payment_method = $5,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''),
			payment_method, description, created_at, updated_at
	`, id, status, status == "PAID", paymentDate, paymentMethod).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.DueDate, &fee.PaymentMethod, &fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	return fee, err
}

func scanFee(row interface{ Scan(dest ...any) error }, fee *Fee) error {
	return row.Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.DueDate, &fee.PaymentMethod, &fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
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
