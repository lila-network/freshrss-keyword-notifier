package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	os.Setenv("FRESHRSS_URL", "https://rss.example.com")
	os.Setenv("FRESHRSS_API_TOKEN", "my-token")
	os.Setenv("FRESHRSS_USER", "my-user")
	os.Setenv("FRESHRSS_PASSWORD", "my-password")
	os.Setenv("ALERT_CATEGORIES", "Category1,Category2")
	os.Setenv("ALERT_KEYWORDS", "Keyword1,Keyword2")
	os.Setenv("DISCORD_HOOK_URL", "https://discord.com/webhook")

	defer func() {
		os.Unsetenv("FRESHRSS_URL")
		os.Unsetenv("FRESHRSS_API_TOKEN")
		os.Unsetenv("FRESHRSS_USER")
		os.Unsetenv("FRESHRSS_PASSWORD")
		os.Unsetenv("ALERT_CATEGORIES")
		os.Unsetenv("ALERT_KEYWORDS")
		os.Unsetenv("DISCORD_HOOK_URL")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error loading config: %v", err)
	}

	if cfg.FreshRSSUrl != "https://rss.example.com" {
		t.Errorf("expected FreshRSSUrl 'https://rss.example.com', got '%s'", cfg.FreshRSSUrl)
	}
	if cfg.FreshRSSApiToken != "my-token" {
		t.Errorf("expected FreshRSSApiToken 'my-token', got '%s'", cfg.FreshRSSApiToken)
	}
	if cfg.FreshRSSUser != "my-user" {
		t.Errorf("expected FreshRSSUser 'my-user', got '%s'", cfg.FreshRSSUser)
	}
	if cfg.FreshRSSPassword != "my-password" {
		t.Errorf("expected FreshRSSPassword 'my-password', got '%s'", cfg.FreshRSSPassword)
	}
	if len(cfg.Categories) != 2 || cfg.Categories[0] != "Category1" || cfg.Categories[1] != "Category2" {
		t.Errorf("unexpected Categories: %v", cfg.Categories)
	}
	if len(cfg.Keywords) != 2 || cfg.Keywords[0] != "Keyword1" || cfg.Keywords[1] != "Keyword2" {
		t.Errorf("unexpected Keywords: %v", cfg.Keywords)
	}
	if cfg.DiscordHookUrl != "https://discord.com/webhook" {
		t.Errorf("expected DiscordHookUrl 'https://discord.com/webhook', got '%s'", cfg.DiscordHookUrl)
	}
}
