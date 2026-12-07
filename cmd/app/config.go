package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type config struct {
	HTTPAddr          string
	DatabasePath      string
	ZiphAPIKey        string
	ZiphWebhookSecret string
}

func loadConfig() (config, error) {
	c := config{DatabasePath: "./data/app.db"}
	port := "8080"
	if value, ok := os.LookupEnv("PORT"); ok {
		port = value
	}

	if value, ok := os.LookupEnv("DATABASE_PATH"); ok {
		c.DatabasePath = value
	}

	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return c, fmt.Errorf("PORT must be 1–65535")
	}
	c.HTTPAddr = ":" + strconv.Itoa(n)

	if strings.TrimSpace(c.DatabasePath) == "" || c.DatabasePath == ":memory:" {
		return c, fmt.Errorf("DATABASE_PATH must name a persistent SQLite file")
	}

	c.ZiphAPIKey = os.Getenv("ZIPH_API_KEY")
	if strings.TrimSpace(c.ZiphAPIKey) == "" {
		return c, fmt.Errorf("ZIPH_API_KEY is required")
	}

	c.ZiphWebhookSecret = os.Getenv("ZIPH_WEBHOOK_SECRET")

	return c, nil
}
