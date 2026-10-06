package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"school-management/internal/attendance"
	"school-management/internal/auth"
	"school-management/internal/classroom"
	"school-management/internal/config"
	"school-management/internal/dashboard"
	"school-management/internal/database"
	"school-management/internal/exam"
	"school-management/internal/fee"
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
	authHandler := auth.NewHandler(db, appConfig.JWTSecret)
	authHandler.RegisterRoutes(router)
	studentHandler := student.NewHandler(student.NewRepository(db))
	student.RegisterRoutes(router, studentHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	teacherHandler := teacher.NewHandler(teacher.NewRepository(db))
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
	feeHandler := fee.NewHandler(fee.NewRepository(db))
	fee.RegisterRoutes(router, feeHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	noticeHandler := notice.NewHandler(notice.NewRepository(db))
	notice.RegisterRoutes(router, noticeHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)
	dashboardHandler := dashboard.NewHandler(dashboard.NewRepository(db))
	dashboard.RegisterRoutes(router, dashboardHandler, authHandler.AuthenticationMiddleware(), authHandler.RequireRoles)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":{"status":"ok"}}`))
	})

	address := ":" + appConfig.Port
	log.Printf("School Management API listening on %s", address)
	if err := http.ListenAndServe(address, router); err != nil {
		log.Fatal(err)
	}
}
