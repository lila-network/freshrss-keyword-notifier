package main

import (
	"context"
	"fmt"
	"os"

	"github.com/lila-network/freshrss-keyword-notifier/internal/config"
	"github.com/lila-network/freshrss-keyword-notifier/internal/freshrss"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	client := freshrss.NewClient(cfg.FreshRSSUrl, cfg.FreshRSSApiToken, nil)
	ctx := context.Background()

	if client.AuthToken() == "" {
		if cfg.FreshRSSUser != "" && cfg.FreshRSSPassword != "" {
			if err := client.Login(ctx, cfg.FreshRSSUser, cfg.FreshRSSPassword); err != nil {
				fmt.Printf("Error logging in to FreshRSS: %v\n", err)
				os.Exit(1)
			}
		} else {
			fmt.Printf("Error: neither FRESHRSS_API_TOKEN nor FRESHRSS_USER & FRESHRSS_PASSWORD provided\n")
			os.Exit(1)
		}
	}

	service := freshrss.NewService(client)

	matches, err := service.FindMatchingFeedTitles(ctx, cfg.Categories, cfg.Keywords)
	if err != nil {
		fmt.Printf("Error fetching matching feed titles: %v\n", err)
		os.Exit(1)
	}

	for feedName, titles := range matches {
		fmt.Printf("Feed: %s\n", feedName)
		for _, title := range titles {
			fmt.Printf("  - %s\n", title)
		}
	}
}
