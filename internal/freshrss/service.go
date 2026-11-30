package freshrss

import (
	"context"
	"fmt"
	"strings"
)

const ReadStateCategory = "user/-/state/com.google/read"

type Service struct {
	client *Client
}

func NewService(client *Client) *Service {
	return &Service{
		client: client,
	}
}

// BelongsToCategory checks if a subscription belongs to any of the target categories.
// If targetCategories is empty, it returns true (matches all).
func BelongsToCategory(sub FreshRSSSubscriptionItem, targetCategories []string) bool {
	if len(targetCategories) == 0 {
		return true
	}

	for _, target := range targetCategories {
		trimmedTarget := strings.TrimSpace(target)
		if trimmedTarget == "" {
			continue
		}
		for _, cat := range sub.Categories {
			if strings.EqualFold(strings.TrimSpace(cat.Label), trimmedTarget) ||
				strings.EqualFold(strings.TrimSpace(cat.ID), trimmedTarget) {
				return true
			}
		}
	}

	return false
}

// IsUnread checks if the feed item is unread (does not contain the read state category).
func IsUnread(item FreshRSSFeedItem) bool {
	for _, cat := range item.Categories {
		if strings.EqualFold(strings.TrimSpace(cat), ReadStateCategory) {
			return false
		}
	}
	return true
}

// MatchesKeywords checks if the title or summary content contains at least one of the keywords (case-insensitive).
// If keywords is empty, it returns true.
func MatchesKeywords(item FreshRSSFeedItem, keywords []string) bool {
	if len(keywords) == 0 {
		return true
	}

	titleLower := strings.ToLower(item.Title)
	contentLower := strings.ToLower(item.Summary.Content)

	for _, kw := range keywords {
		trimmedKw := strings.TrimSpace(kw)
		if trimmedKw == "" {
			continue
		}
		kwLower := strings.ToLower(trimmedKw)
		if strings.Contains(titleLower, kwLower) || strings.Contains(contentLower, kwLower) {
			return true
		}
	}

	return false
}

// FindMatchingFeedTitles fetches subscriptions, filters by categories, fetches feed items for each,
// and returns a map of Feed-Name to a list of unread RSS titles that contain at least one keyword.
func (s *Service) FindMatchingFeedTitles(ctx context.Context, categories []string, keywords []string) (map[string][]string, error) {
	subs, err := s.client.GetSubscriptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("error fetching subscriptions: %w", err)
	}

	results := make(map[string][]string)

	for _, sub := range subs {
		if !BelongsToCategory(sub, categories) {
			continue
		}

		feed, err := s.client.GetFeedItems(ctx, sub.ID)
		if err != nil {
			return nil, fmt.Errorf("error fetching feed items for '%s' (%s): %w", sub.Title, sub.ID, err)
		}

		var matchingTitles []string
		for _, item := range feed.Items {
			if !IsUnread(item) {
				continue
			}

			if MatchesKeywords(item, keywords) {
				matchingTitles = append(matchingTitles, item.Title)
			}
		}

		if len(matchingTitles) > 0 {
			feedName := sub.Title
			if feedName == "" {
				feedName = sub.ID
			}
			results[feedName] = matchingTitles
		}
	}

	return results, nil
}
