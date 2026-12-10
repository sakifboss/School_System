package student

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	database *pgxpool.Pool
}

func NewRepository(database *pgxpool.Pool) *Repository {
	return &Repository{database: database}
}

func (repository *Repository) Create(ctx context.Context, values input) (Student, error) {
	var student Student
	err := repository.database.QueryRow(ctx, `
		INSERT INTO students (student_id, name, email, phone, date_of_birth, gender, address, class_id)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::DATE, $6, $7, $8)
		RETURNING id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), (user_id IS NOT NULL), created_at, updated_at
	`, values.StudentID, values.Name, values.Email, values.Phone, values.DateOfBirth, values.Gender, values.Address, values.ClassID).Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID,
		&student.AccountLinked, &student.CreatedAt, &student.UpdatedAt,
	)
	if err != nil {
		return Student{}, normalizeDatabaseError(err)
	}
	return student, nil
}

func (repository *Repository) List(ctx context.Context, search string, limit, offset int) ([]Student, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM students
		WHERE deleted_at IS NULL
			AND ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\' OR student_id ILIKE $1 ESCAPE '\' OR email ILIKE $1 ESCAPE '\')
	`, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), (user_id IS NOT NULL), created_at, updated_at
		FROM students
		WHERE deleted_at IS NULL
			AND ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\' OR student_id ILIKE $1 ESCAPE '\' OR email ILIKE $1 ESCAPE '\')
		ORDER BY id LIMIT $2 OFFSET $3
	`, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	students := make([]Student, 0)
	for rows.Next() {
		var student Student
		if err := scanStudent(rows, &student); err != nil {
			return nil, 0, err
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return students, total, nil
}

func (repository *Repository) ListForTeacher(ctx context.Context, userID int64, search string, limit, offset int) ([]Student, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM students s
		JOIN classes c ON c.id = s.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE t.user_id = $1 AND s.deleted_at IS NULL AND t.deleted_at IS NULL
			AND ($2::TEXT = '' OR s.name ILIKE $2 ESCAPE '\' OR s.student_id ILIKE $2 ESCAPE '\' OR s.email ILIKE $2 ESCAPE '\')
	`, userID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT s.id, s.student_id, s.name, s.email, s.phone,
			COALESCE(TO_CHAR(s.date_of_birth, 'YYYY-MM-DD'), ''), s.gender, s.address,
			COALESCE(s.class_id, 0), (s.user_id IS NOT NULL), s.created_at, s.updated_at
		FROM students s
		JOIN classes c ON c.id = s.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE t.user_id = $1 AND s.deleted_at IS NULL AND t.deleted_at IS NULL
			AND ($2::TEXT = '' OR s.name ILIKE $2 ESCAPE '\' OR s.student_id ILIKE $2 ESCAPE '\' OR s.email ILIKE $2 ESCAPE '\')
		ORDER BY c.name, c.section, s.name, s.id
		LIMIT $3 OFFSET $4
	`, userID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	students := make([]Student, 0)
	for rows.Next() {
		var student Student
		if err := scanStudent(rows, &student); err != nil {
			return nil, 0, err
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return students, total, nil
}

func (repository *Repository) ListForAssignedClass(ctx context.Context, userID, classID int64, search string, limit, offset int) ([]Student, int64, error) {
	var assigned bool
	if err := repository.database.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM classes c JOIN teachers t ON t.id = c.teacher_id
			WHERE c.id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
		)
	`, classID, userID).Scan(&assigned); err != nil {
		return nil, 0, err
	}
	if !assigned {
		return nil, 0, errClassNotAssigned
	}
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM students
		WHERE class_id = $1 AND deleted_at IS NULL
			AND ($2::TEXT = '' OR name ILIKE $2 ESCAPE '\' OR student_id ILIKE $2 ESCAPE '\' OR email ILIKE $2 ESCAPE '\')
	`, classID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), (user_id IS NOT NULL), created_at, updated_at
		FROM students
		WHERE class_id = $1 AND deleted_at IS NULL
			AND ($2::TEXT = '' OR name ILIKE $2 ESCAPE '\' OR student_id ILIKE $2 ESCAPE '\' OR email ILIKE $2 ESCAPE '\')
		ORDER BY name, id LIMIT $3 OFFSET $4
	`, classID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	students := make([]Student, 0)
	for rows.Next() {
		var student Student
		if err := scanStudent(rows, &student); err != nil {
			return nil, 0, err
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return students, total, nil
}

func (repository *Repository) GetForTeacher(ctx context.Context, userID, studentID int64) (Student, error) {
	return scanStudentQuery(repository.database.QueryRow(ctx, `
		SELECT s.id, s.student_id, s.name, s.email, s.phone,
			COALESCE(TO_CHAR(s.date_of_birth, 'YYYY-MM-DD'), ''), s.gender, s.address,
			COALESCE(s.class_id, 0), (s.user_id IS NOT NULL), s.created_at, s.updated_at
		FROM students s
		JOIN classes c ON c.id = s.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE s.id = $1 AND t.user_id = $2 AND s.deleted_at IS NULL AND t.deleted_at IS NULL
	`, studentID, userID))
}

func (repository *Repository) Get(ctx context.Context, id int64) (Student, error) {
	var student Student
	err := repository.database.QueryRow(ctx, `
		SELECT id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), (user_id IS NOT NULL), created_at, updated_at
		FROM students WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID, &student.AccountLinked,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Student{}, err
	}
	if err != nil {
		return Student{}, err
	}
	return student, nil
}

func (repository *Repository) Update(ctx context.Context, id int64, values input) (Student, error) {
	var student Student
	err := repository.database.QueryRow(ctx, `
		UPDATE students SET
			student_id = $2, name = $3, email = $4, phone = $5,
			date_of_birth = NULLIF($6, '')::DATE, gender = $7, address = $8,
			class_id = $9, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), (user_id IS NOT NULL), created_at, updated_at
	`, id, values.StudentID, values.Name, values.Email, values.Phone, values.DateOfBirth, values.Gender, values.Address, values.ClassID).Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID, &student.AccountLinked,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Student{}, err
	}
	if err != nil {
		return Student{}, normalizeDatabaseError(err)
	}
	return student, nil
}

func (repository *Repository) ListAvailableAccounts(ctx context.Context) ([]StudentAccount, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT u.id, u.name, u.email, u.created_at
		FROM users u
		WHERE u.role = 'STUDENT'
			AND NOT EXISTS (SELECT 1 FROM students s WHERE s.user_id = u.id)
		ORDER BY u.name, u.id
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	accounts := make([]StudentAccount, 0)
	for rows.Next() {
		var account StudentAccount
		if err := rows.Scan(&account.ID, &account.Name, &account.Email, &account.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func (repository *Repository) LinkAccount(ctx context.Context, studentID, userID int64) (Student, error) {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return Student{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var studentEmail string
	var currentUserID pgtype.Int8
	err = tx.QueryRow(ctx, `
		SELECT email, user_id FROM students WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
	`, studentID).Scan(&studentEmail, &currentUserID)
	if err != nil {
		return Student{}, err
	}
	if currentUserID.Valid && currentUserID.Int64 != userID {
		return Student{}, errAccountConflict
	}

	var accountEmail, role string
	var accountAlreadyLinked bool
	err = tx.QueryRow(ctx, `
		SELECT u.email, u.role,
			EXISTS (SELECT 1 FROM students s WHERE s.user_id = u.id AND s.id <> $2)
		FROM users u WHERE u.id = $1
	`, userID, studentID).Scan(&accountEmail, &role, &accountAlreadyLinked)
	if err != nil {
		return Student{}, errInvalidStudentAccount
	}
	if role != "STUDENT" || !strings.EqualFold(accountEmail, studentEmail) {
		return Student{}, errInvalidStudentAccount
	}
	if accountAlreadyLinked {
		return Student{}, errAccountConflict
	}

	if !currentUserID.Valid {
		if _, err := tx.Exec(ctx, `UPDATE students SET user_id = $2, updated_at = NOW() WHERE id = $1`, studentID, userID); err != nil {
			return Student{}, normalizeDatabaseError(err)
		}
	}

	student, err := scanStudentQuery(tx.QueryRow(ctx, `
		SELECT id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), (user_id IS NOT NULL), created_at, updated_at
		FROM students WHERE id = $1 AND deleted_at IS NULL
	`, studentID))
	if err != nil {
		return Student{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Student{}, err
	}
	return student, nil
}

func (repository *Repository) Dashboard(ctx context.Context, userID int64) (StudentDashboard, error) {
	var dashboard StudentDashboard
	if err := txScanStudent(repository.database.QueryRow(ctx, `
		SELECT s.id, s.student_id, s.name, s.email, s.phone,
			COALESCE(TO_CHAR(s.date_of_birth, 'YYYY-MM-DD'), ''), s.gender, s.address,
			COALESCE(s.class_id, 0), (s.user_id IS NOT NULL), s.created_at, s.updated_at
		FROM students s WHERE s.user_id = $1 AND s.deleted_at IS NULL
	`, userID), &dashboard.Profile); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StudentDashboard{}, errProfileNotLinked
		}
		return StudentDashboard{}, err
	}

	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE status <> 'LEAVE'), COUNT(*) FILTER (WHERE status IN ('PRESENT', 'LATE'))
		FROM attendance WHERE student_id = $1
	`, dashboard.Profile.ID).Scan(&dashboard.AttendanceCount, &dashboard.PresentCount); err != nil {
		return StudentDashboard{}, err
	}
	if dashboard.AttendanceCount > 0 {
		dashboard.AttendancePercentage = float64(dashboard.PresentCount) * 100 / float64(dashboard.AttendanceCount)
	}

	rows, err := repository.database.Query(ctx, `
		SELECT e.name, sub.name, r.marks, r.grade, r.created_at
		FROM results r
		JOIN exams e ON e.id = r.exam_id
		JOIN subjects sub ON sub.id = r.subject_id
		WHERE r.student_id = $1
		ORDER BY r.created_at DESC, r.id DESC
		LIMIT 5
	`, dashboard.Profile.ID)
	if err != nil {
		return StudentDashboard{}, err
	}
	dashboard.RecentResults = make([]RecentResult, 0)
	for rows.Next() {
		var result RecentResult
		if err := rows.Scan(&result.ExamName, &result.Subject, &result.Marks, &result.Grade, &result.CreatedAt); err != nil {
			rows.Close()
			return StudentDashboard{}, err
		}
		dashboard.RecentResults = append(dashboard.RecentResults, result)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return StudentDashboard{}, err
	}

	noticeRows, err := repository.database.Query(ctx, `
		SELECT id, title, created_at FROM notices
		ORDER BY created_at DESC, id DESC
		LIMIT 5
	`)
	if err != nil {
		return StudentDashboard{}, err
	}
	dashboard.RecentNotices = make([]RecentNotice, 0)
	for noticeRows.Next() {
		var notice RecentNotice
		if err := noticeRows.Scan(&notice.ID, &notice.Title, &notice.CreatedAt); err != nil {
			noticeRows.Close()
			return StudentDashboard{}, err
		}
		dashboard.RecentNotices = append(dashboard.RecentNotices, notice)
	}
	err = noticeRows.Err()
	noticeRows.Close()
	if err != nil {
		return StudentDashboard{}, err
	}
	return dashboard, nil
}

type queryRowScanner interface{ Scan(dest ...any) error }

func scanStudentQuery(row queryRowScanner) (Student, error) {
	var student Student
	err := row.Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID,
		&student.AccountLinked, &student.CreatedAt, &student.UpdatedAt,
	)
	return student, err
}

func txScanStudent(row queryRowScanner, student *Student) error {
	value, err := scanStudentQuery(row)
	if err != nil {
		return err
	}
	*student = value
	return nil
}

func (repository *Repository) Delete(ctx context.Context, id int64) error {
	result, err := repository.database.Exec(ctx, `UPDATE students SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStudent(row rowScanner, student *Student) error {
	return row.Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID,
		&student.AccountLinked, &student.CreatedAt, &student.UpdatedAt,
	)
}

func normalizeDatabaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return errConflict
		case "23503", "23514", "22007", "22008":
			return errInvalidReference
		}
	}
	return fmt.Errorf("student database operation: %w", err)
}

var (
	errConflict              = errors.New("student ID or email is already in use")
	errInvalidReference      = errors.New("class_id does not refer to an existing class")
	errInvalidStudentAccount = errors.New("selected account must have the same email as this student and the STUDENT role")
	errAccountConflict       = errors.New("student or account is already linked")
	errProfileNotLinked      = errors.New("your login is not linked to a student profile yet; ask the school admin to link it")
	errClassNotAssigned      = errors.New("this class is not assigned to your teacher account")
)
