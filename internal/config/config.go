package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config contains the settings needed to start the API.
type Config struct {
	Port               string
	DatabaseURL        string
	JWTSecret          string
	CORSAllowedOrigins []string
	SchoolTimezone     string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	timezone := os.Getenv("SCHOOL_TIMEZONE")
	if timezone == "" {
		timezone = "Asia/Dhaka"
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Config{}, fmt.Errorf("SCHOOL_TIMEZONE %q is not a valid IANA timezone: %w", timezone, err)
	}

	corsOrigins := []string{"http://localhost:3000"}
	if raw := os.Getenv("CORS_ALLOWED_ORIGINS"); strings.TrimSpace(raw) != "" {
		corsOrigins = corsOrigins[:0]
		for _, origin := range strings.Split(raw, ",") {
			if origin = strings.TrimSpace(origin); origin != "" {
				corsOrigins = append(corsOrigins, origin)
			}
		}
		if len(corsOrigins) == 0 {
			corsOrigins = []string{"http://localhost:3000"}
		}
	}

	return Config{
		Port:               port,
		DatabaseURL:        databaseURL,
		JWTSecret:          jwtSecret,
		CORSAllowedOrigins: corsOrigins,
		SchoolTimezone:     timezone,
	}, nil
}
