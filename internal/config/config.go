package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	BotToken         string
	DatabaseURL      string
	AdminTelegramIDs map[int64]struct{}
}

func Load() (*Config, error) {
	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		return nil, errors.New("BOT_TOKEN is required")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	adminIDs, err := parseAdminTelegramIDs(os.Getenv("ADMIN_TELEGRAM_IDS"))
	if err != nil {
		return nil, err
	}

	return &Config{
		BotToken:         botToken,
		DatabaseURL:      databaseURL,
		AdminTelegramIDs: adminIDs,
	}, nil
}

func parseAdminTelegramIDs(raw string) (map[int64]struct{}, error) {
	result := make(map[int64]struct{})

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return result, nil
	}

	parts := strings.Split(raw, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, err
		}

		result[id] = struct{}{}
	}

	return result, nil
}
