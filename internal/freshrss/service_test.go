package freshrss

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBelongsToCategory(t *testing.T) {
	sub := FreshRSSSubscriptionItem{
		ID:    "feed/25",
		Title: "Authentik",
		Categories: []struct {
			ID    string `json:"id"`
			Label string `json:"label"`
		}{
			{
				ID:    "user/-/label/Application Releases",
				Label: "Application Releases",
			},
		},
	}

	tests := []struct {
		name       string
		categories []string
		expected   bool
	}{
		{
			name:       "empty categories matches all",
			categories: []string{},
			expected:   true,
		},
		{
			name:       "exact label match",
			categories: []string{"Application Releases"},
			expected:   true,
		},
		{
			name:       "case-insensitive label match",
			categories: []string{"application releases"},
			expected:   true,
		},
		{
			name:       "ID match",
			categories: []string{"user/-/label/Application Releases"},
			expected:   true,
		},
		{
			name:       "multiple categories with one matching",
			categories: []string{"Other Category", "application releases"},
			expected:   true,
		},
		{
			name:       "no match",
			categories: []string{"Security News"},
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BelongsToCategory(sub, tt.categories)
			if got != tt.expected {
				t.Errorf("BelongsToCategory() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsUnread(t *testing.T) {
	unreadItem := FreshRSSFeedItem{
		Title: "Unread Article",
		Categories: []string{
			"user/-/state/com.google/reading-list",
			"user/-/label/Application Releases",
		},
	}

	readItem := FreshRSSFeedItem{
		Title: "Read Article",
		Categories: []string{
			"user/-/state/com.google/reading-list",
			"user/-/state/com.google/read",
		},
	}

	if !IsUnread(unreadItem) {
		t.Errorf("expected unreadItem to be unread, got false")
	}

	if IsUnread(readItem) {
		t.Errorf("expected readItem to not be unread, got true")
	}
}

func TestMatchesKeywords(t *testing.T) {
	item := FreshRSSFeedItem{
		Title: "Security update released for WebApp",
		Summary: struct {
			Content string `json:"content"`
		}{
			Content: "This release fixes a critical vulnerability CVE-2026-1234 in the authentication module.",
		},
	}

	tests := []struct {
		name     string
		keywords []string
		expected bool
	}{
		{
			name:     "empty keywords matches all",
			keywords: []string{},
			expected: true,
		},
		{
			name:     "keyword in title (case insensitive)",
			keywords: []string{"SECURITY"},
			expected: true,
		},
		{
			name:     "keyword in content (case insensitive)",
			keywords: []string{"cve-2026-1234"},
			expected: true,
		},
		{
			name:     "keyword in content - authentication",
			keywords: []string{"Authentication"},
			expected: true,
		},
		{
			name:     "multiple keywords with one match",
			keywords: []string{"wordpress", "critical"},
			expected: true,
		},
		{
			name:     "no match",
			keywords: []string{"kubernetes", "docker"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MatchesKeywords(item, tt.keywords)
			if got != tt.expected {
				t.Errorf("MatchesKeywords() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestFindMatchingFeedTitles_IntegrationWithExamples(t *testing.T) {
	subJSON, err := os.ReadFile(filepath.Join("..", "..", "examples", "SubscriptionRequest.json"))
	if err != nil {
		t.Fatalf("failed to read SubscriptionRequest.json: %v", err)
	}

	feedJSON, err := os.ReadFile(filepath.Join("..", "..", "examples", "FeedRequest.json"))
	if err != nil {
		t.Fatalf("failed to read FeedRequest.json: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "GoogleLogin auth=test-token" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if r.URL.Path == "/api/greader.php/reader/api/0/subscription/list" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(subJSON)
			return
		}

		if r.URL.Path == "/api/greader.php/reader/api/0/stream/contents/feed/25" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(feedJSON)
			return
		}

		// Other feeds return empty items
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"stream","items":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token", server.Client())
	service := NewService(client)

	// Search for "Release 2026.8.0" (which is unread) and "rc7" (which is read)
	categories := []string{"Application Releases"}
	keywords := []string{"2026.8.0"}

	results, err := service.FindMatchingFeedTitles(context.Background(), categories, keywords)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	titles, exists := results["Authentik"]
	if !exists {
		t.Fatalf("expected 'Authentik' in results, got %v", results)
	}

	// Should contain "Release 2026.8.0", but NOT "Release 2026.8.0-rc7" because rc7 is marked read
	if len(titles) != 1 {
		t.Fatalf("expected 1 unread matching item, got %d: %v", len(titles), titles)
	}

	if titles[0] != "Release 2026.8.0" {
		t.Errorf("expected title 'Release 2026.8.0', got '%s'", titles[0])
	}
}
