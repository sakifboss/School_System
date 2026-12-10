package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"school-management/internal/attendance"
	"school-management/internal/auth"
	"school-management/internal/classroom"
	"school-management/internal/config"
	"school-management/internal/dashboard"
	"school-management/internal/database"
	"school-management/internal/exam"
	"school-management/internal/fee"
	httpxpkg "school-management/internal/httpx"
	apimiddleware "school-management/internal/middleware"
	"school-management/internal/notice"
	"school-management/internal/result"
	"school-management/internal/student"
	"school-management/internal/subject"
	"school-management/internal/teacher"
)

func main() {
	appConfig, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	startupContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Open(startupContext, appConfig.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(startupContext, db); err != nil {
		log.Fatal(err)
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(apimiddleware.CORS(appConfig.CORSAllowedOrigins))

	authHandler := auth.NewHandler(db, appConfig.JWTSecret)
	authHandler.RegisterRoutes(router)
	studentHandler := student.NewHandler(student.NewRepository(db))
	student.RegisterRoutes(router, studentHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	teacherHandler := teacher.NewHandler(teacher.NewRepository(db, appConfig.SchoolTimezone))
	teacher.RegisterRoutes(router, teacherHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	classHandler := classroom.NewHandler(classroom.NewRepository(db))
	classroom.RegisterRoutes(router, classHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	subjectHandler := subject.NewHandler(subject.NewRepository(db))
	subject.RegisterRoutes(router, subjectHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	attendanceHandler := attendance.NewHandler(attendance.NewRepository(db), db)
	attendance.RegisterRoutes(router, attendanceHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	examHandler := exam.NewHandler(exam.NewRepository(db))
	exam.RegisterRoutes(router, examHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	resultHandler := result.NewHandler(result.NewRepository(db), db)
	result.RegisterRoutes(router, resultHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	feeHandler := fee.NewHandler(fee.NewRepository(db, appConfig.SchoolTimezone), appConfig.SchoolTimezone)
	fee.RegisterRoutes(router, feeHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	noticeHandler := notice.NewHandler(notice.NewRepository(db))
	notice.RegisterRoutes(router, noticeHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	dashboardHandler := dashboard.NewHandler(dashboard.NewRepository(db))
	dashboard.RegisterRoutes(router, dashboardHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			httpxpkg.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{"data": map[string]string{"status": "error"}})
			return
		}
		httpxpkg.WriteJSON(w, http.StatusOK, map[string]any{"data": map[string]string{"status": "ok"}})
	})

	server := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	shutdownContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-shutdownContext.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}()

	log.Printf("School Management API listening on %s (timezone %s)", server.Addr, appConfig.SchoolTimezone)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	log.Print("School Management API stopped")
}
