package config

type Config struct {
	FreshRSSUrl      string   `env:"FRESHRSS_URL"`
	FreshRSSApiToken string   `env:"FRESHRSS_API_TOKEN"`
	FreshRSSUser     string   `env:"FRESHRSS_USER"`
	FreshRSSPassword string   `env:"FRESHRSS_PASSWORD"`
	Categories       []string `env:"ALERT_CATEGORIES"`
	Keywords         []string `env:"ALERT_KEYWORDS"`
	DiscordHookUrl   string   `env:"DISCORD_HOOK_URL"`
}
