package config

import (
	"log"
	"os"
)

// Config holds all base configuration for Gravity Claw.
// We keep memory usage low by not using heavy config parsers where unnecessary.
type Config struct {
	MasterBotToken    string
	TraderBotToken    string
	AssistantBotToken string
	LLMAPIKey         string

	// Level 3 Integrations
	NotionAPIKey   string
	GDocsCredsPath string
	ChromePath     string
}

// Load reads required configuration from environment variables.
func Load() *Config {
	cfg := &Config{
		MasterBotToken:    getEnv("TELEGRAM_MASTER_BOT_TOKEN", ""),
		TraderBotToken:    getEnv("TELEGRAM_TRADER_BOT_TOKEN", ""),
		AssistantBotToken: getEnv("TELEGRAM_ASSISTANT_BOT_TOKEN", ""),
		LLMAPIKey:         getEnv("LLM_API_KEY", ""),
		NotionAPIKey:      getEnv("NOTION_API_KEY", ""),
		GDocsCredsPath:    getEnv("GDOCS_CREDS_PATH", ""),
		ChromePath:        getEnv("CHROME_PATH", "/data/data/com.termux/files/usr/bin/chromium"),
	}

	if cfg.MasterBotToken == "" {
		log.Println("WARNING: TELEGRAM_MASTER_BOT_TOKEN is not set.")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
