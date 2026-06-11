package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName           string
	AppBaseURL        string
	Port              string
	DatabasePath      string
	TicketStoragePath string
	AWSRegion         string
	SESSenderEmail    string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		AppName:           env("APP_NAME", "CineCloud"),
		AppBaseURL:        strings.TrimRight(env("APP_BASE_URL", "http://localhost:8080"), "/"),
		Port:              env("PORT", "8080"),
		DatabasePath:      env("DATABASE_PATH", "./cinecloud.db"),
		TicketStoragePath: env("TICKET_STORAGE_PATH", "./storage/tickets"),
		AWSRegion:         env("AWS_REGION", "ap-south-1"),
		SESSenderEmail:    strings.TrimSpace(os.Getenv("SES_SENDER_EMAIL")),
	}
}

func (c Config) SESConfigured() bool {
	return c.SESSenderEmail != ""
}

func (c Config) Validate() error {
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("PORT must be a number between 1 and 65535")
	}
	baseURL, err := url.ParseRequestURI(c.AppBaseURL)
	if err != nil || (baseURL.Scheme != "http" && baseURL.Scheme != "https") || baseURL.Host == "" {
		return fmt.Errorf("APP_BASE_URL must be a complete http or https URL")
	}
	if (baseURL.Path != "" && baseURL.Path != "/") || baseURL.RawQuery != "" || baseURL.Fragment != "" {
		return fmt.Errorf("APP_BASE_URL must not contain a path, query, or fragment")
	}
	if strings.TrimSpace(c.DatabasePath) == "" {
		return fmt.Errorf("DATABASE_PATH cannot be empty")
	}
	if strings.TrimSpace(c.TicketStoragePath) == "" {
		return fmt.Errorf("TICKET_STORAGE_PATH cannot be empty")
	}
	return nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
