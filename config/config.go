package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DiscordToken string
	DBLogin      string
	DBPass       string
	DBHost       string
	DBName       string
	WebhookURL   string
	MetricAPIURL string
	DevGuildID   string
	ClearGlobal  bool

	// Social publishing (former publish-bot). Empty tokens disable that channel.
	VKToken           string
	TelegramToken     string
	VKChannelID       string
	TelegramChannelID string
	PublishDataFile   string
	PublishSendEvery  time.Duration
}

func Load() (Config, error) {
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		token = os.Getenv("TOKEN")
	}
	if token == "" {
		return Config{}, fmt.Errorf("DISCORD_TOKEN or TOKEN is required")
	}

	cfg := Config{
		DiscordToken: token,
		DBLogin:      os.Getenv("DBLOGIN"),
		DBPass:       os.Getenv("DBPASS"),
		DBHost:       os.Getenv("DBHOST"),
		DBName:       os.Getenv("DBNAME"),
		WebhookURL:   strings.TrimSpace(os.Getenv("WEBHOOK_URL")),
		MetricAPIURL: strings.TrimSpace(os.Getenv("METRIC_API_URL")),
		DevGuildID:   strings.TrimSpace(os.Getenv("DEV_GUILD_ID")),
		ClearGlobal: strings.EqualFold(strings.TrimSpace(os.Getenv("CLEAR_GLOBAL_COMMANDS")), "true") ||
			strings.TrimSpace(os.Getenv("CLEAR_GLOBAL_COMMANDS")) == "1",
		VKToken:           strings.TrimSpace(os.Getenv("VK_TOKEN")),
		TelegramToken:     strings.TrimSpace(os.Getenv("TELEGRAM_TOKEN")),
		VKChannelID:       envOr("VK_CHANNEL_ID", "-204249723"),
		TelegramChannelID: envOr("TELEGRAM_CHANNEL_ID", "-1001959484763"),
		PublishDataFile:   envOr("PUBLISH_DATA_FILE", "publish-data.json"),
		PublishSendEvery:  envDuration("PUBLISH_SEND_INTERVAL", 15*time.Minute),
	}

	if cfg.DBLogin == "" || cfg.DBHost == "" || cfg.DBName == "" {
		return Config{}, fmt.Errorf("DBLOGIN, DBHOST, and DBNAME are required")
	}

	return cfg, nil
}

func envOr(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

// envDuration accepts Go durations ("5m") and plain milliseconds ("300000"),
// which is how publish-bot stored its intervals.
func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	if d, err := time.ParseDuration(v); err == nil && d > 0 {
		return d
	}
	if ms, err := strconv.ParseInt(v, 10, 64); err == nil && ms > 0 {
		return time.Duration(ms) * time.Millisecond
	}
	return fallback
}

func (c Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci&multiStatements=true",
		c.DBLogin, c.DBPass, c.DBHost, c.DBName)
}
