package configs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

var AppSettings Configs

func Load() error {
	dir, _ := os.Getwd()
	for i := 0; i < 5; i++ {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			_ = godotenv.Load(envPath)
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	postgresUser, err := envRequired("POSTGRES_USER")
	if err != nil {
		return err
	}
	postgresPassword, err := envRequired("POSTGRES_PASSWORD")
	if err != nil {
		return err
	}
	jwksURL, err := envRequired("AUTH_JWKS_URL")
	if err != nil {
		return err
	}
	activeOneURL, err := envRequired("ACTIVEONE_URL")
	if err != nil {
		return err
	}

	AppSettings = Configs{
		AppParams: AppParams{
			ServerURL:  envString("SERVER_URL", "localhost"),
			ServerName: envString("SERVER_NAME", "Onboarding"),
			PortRun:    envString("SERVER_PORT", "8082"),
			GinMode:    envString("GIN_MODE", "debug"),
		},
		PostgresParams: PostgresParams{
			Host:     envString("POSTGRES_HOST", "localhost"),
			Port:     envString("POSTGRES_PORT", "5432"),
			User:     postgresUser,
			Password: postgresPassword,
			Database: envString("POSTGRES_DATABASE", "onboarding"),
			SSLMode:  envString("POSTGRES_SSLMODE", "disable"),
		},
		AuthParams: AuthParams{
			JWKSURL: jwksURL,
		},
		ActiveOneParams: ActiveOneParams{
			BaseURL:    strings.TrimRight(activeOneURL, "/"),
			ServiceKey: envString("ACTIVEONE_SERVICE_KEY", ""),
		},
	}
	return nil
}

func envString(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envRequired(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("%s is empty", key)
	}
	return value, nil
}
