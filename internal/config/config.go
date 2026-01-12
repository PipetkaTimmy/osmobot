package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port       string
	CORSOrigin string

	TGBotToken string
	TGChatID   string
	TGThreadID *int
}

func Load(dotEnvPath string) (Config, error) {
	if dotEnvPath != "" {
		if err := loadDotEnv(dotEnvPath); err != nil {
			return Config{}, err
		}
	}

	cfg := Config{
		Port:       strings.TrimSpace(os.Getenv("PORT")),
		CORSOrigin: strings.TrimSpace(os.Getenv("CORS_ORIGIN")),
		TGBotToken: strings.TrimSpace(os.Getenv("TG_BOT_TOKEN")),
		TGChatID:   strings.TrimSpace(os.Getenv("TG_CHAT_ID")),
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.CORSOrigin == "" {
		return Config{}, errors.New("CORS_ORIGIN is required")
	}
	if cfg.TGBotToken == "" || cfg.TGChatID == "" {
		return Config{}, errors.New("TG_BOT_TOKEN and TG_CHAT_ID are required")
	}

	if threadStr := strings.TrimSpace(os.Getenv("TG_THREAD_ID")); threadStr != "" {
		threadID, err := strconv.Atoi(threadStr)
		if err != nil {
			return Config{}, fmt.Errorf("invalid TG_THREAD_ID: %w", err)
		}
		cfg.TGThreadID = &threadID
	}

	return cfg, nil
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}

		value = strings.Trim(value, `"'`)
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
	return scanner.Err()
}
