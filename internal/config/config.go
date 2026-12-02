package config

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr          string
	DatabasePath      string
	LogLevel          slog.Level
	ZiphAPIKey        string
	ZiphWebhookSecret string
}

func Load() (Config, error) {
	c := Config{HTTPAddr: "127.0.0.1:8080", DatabasePath: "./data/app.db"}
	if value, ok := os.LookupEnv("HTTP_ADDR"); ok {
		c.HTTPAddr = value
	}

	if value, ok := os.LookupEnv("DATABASE_PATH"); ok {
		c.DatabasePath = value
	}

	_, port, err := net.SplitHostPort(c.HTTPAddr)
	if err != nil {
		return c, fmt.Errorf("HTTP_ADDR must be host:port: %w", err)
	}

	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return c, fmt.Errorf("HTTP_ADDR port must be 1–65535")
	}

	if strings.TrimSpace(c.DatabasePath) == "" || c.DatabasePath == ":memory:" {
		return c, fmt.Errorf("DATABASE_PATH must name a persistent SQLite file")
	}

	if value, ok := os.LookupEnv("LOG_LEVEL"); ok {
		if err := c.LogLevel.UnmarshalText([]byte(value)); err != nil {
			return c, fmt.Errorf("LOG_LEVEL: %w", err)
		}
	}

	c.ZiphAPIKey = os.Getenv("ZIPH_API_KEY")
	if strings.TrimSpace(c.ZiphAPIKey) == "" {
		return c, fmt.Errorf("ZIPH_API_KEY is required")
	}

	c.ZiphWebhookSecret = os.Getenv("ZIPH_WEBHOOK_SECRET")

	return c, nil
}
