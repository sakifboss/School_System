package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	database  *pgxpool.Pool
	tokenizer TokenManager
}

func NewHandler(database *pgxpool.Pool, jwtSecret string) *Handler {
	return &Handler{
		database:  database,
		tokenizer: TokenManager{secret: []byte(jwtSecret)},
	}
}

func (h *Handler) RegisterRoutes(router chi.Router) {
	router.Post("/api/v1/auth/register", h.Register)
	router.Post("/api/v1/auth/login", h.Login)
	router.Group(func(protected chi.Router) {
		protected.Use(h.tokenizer.Authenticate)
		protected.Get("/api/v1/me", h.Me)
	})
}

func (h *Handler) AuthenticationMiddleware() func(http.Handler) http.Handler {
	return h.tokenizer.Authenticate
}

func (h *Handler) RequireRoles(roles ...string) func(http.Handler) http.Handler {
	return h.tokenizer.RequireRoles(roles...)
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type publicUser struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type authResponse struct {
	User      publicUser `json:"user"`
	Token     string     `json:"token"`
	TokenType string     `json:"token_type"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var input registerRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if err := validateCredentials(input.Name, input.Email, input.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	ctx := r.Context()
	tx, err := h.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize account creation so only the first account can receive ADMIN.
	if _, err := tx.Exec(ctx, `LOCK TABLE users IN EXCLUSIVE MODE`); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	var emailExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, input.Email).Scan(&emailExists); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	if emailExists {
		writeError(w, http.StatusConflict, "email is already registered")
		return
	}

	var userCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	role := "STUDENT"
	if userCount == 0 {
		role = "ADMIN"
	}

	var user publicUser
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, role, created_at, updated_at
	`, input.Name, input.Email, string(passwordHash), role).Scan(
		&user.ID, &user.Name, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	token, err := h.tokenizer.Create(user.ID, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	writeData(w, http.StatusCreated, authResponse{User: user, Token: token, TokenType: "Bearer"})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if input.Email == "" || input.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	var user publicUser
	var passwordHash string
	err := h.database.QueryRow(r.Context(), `
		SELECT id, name, email, role, password_hash, created_at, updated_at
		FROM users WHERE email = $1
	`, input.Email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Role, &passwordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)) != nil) {
		writeError(w, http.StatusUnauthorized, "email or password is incorrect")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not log in")
		return
	}

	token, err := h.tokenizer.Create(user.ID, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not log in")
		return
	}
	writeData(w, http.StatusOK, authResponse{User: user, Token: token, TokenType: "Bearer"})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var user publicUser
	err := h.database.QueryRow(r.Context(), `
		SELECT id, name, email, role, created_at, updated_at
		FROM users WHERE id = $1
	`, userID).Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load profile")
		return
	}
	writeData(w, http.StatusOK, user)
}

func validateCredentials(name, email, password string) error {
	if name == "" || len(name) > 150 {
		return fmt.Errorf("name is required and must be at most 150 characters")
	}
	if len(email) > 255 {
		return fmt.Errorf("email must be at most 255 characters")
	}
	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return fmt.Errorf("a valid email is required")
	}
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	if len([]byte(password)) > 72 {
		return fmt.Errorf("password must be at most 72 bytes")
	}
	return nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fmt.Errorf("request body must contain one JSON object")
	}
	return nil
}

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, map[string]any{"data": data})
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
