package freshrss

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient_BaseURLFormatting(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "https://rss.lila.network",
			expected: "https://rss.lila.network/api/greader.php",
		},
		{
			input:    "https://rss.lila.network/",
			expected: "https://rss.lila.network/api/greader.php",
		},
		{
			input:    "https://rss.lila.network/api/greader.php",
			expected: "https://rss.lila.network/api/greader.php",
		},
		{
			input:    "https://rss.lila.network/api/greader.php/",
			expected: "https://rss.lila.network/api/greader.php",
		},
	}

	for _, tt := range tests {
		c := NewClient(tt.input, "test-token", nil)
		if c.baseURL != tt.expected {
			t.Errorf("NewClient(%q).baseURL = %q, want %q", tt.input, c.baseURL, tt.expected)
		}
	}
}

func TestClient_BuildAuthHeader(t *testing.T) {
	tests := []struct {
		token    string
		expected string
	}{
		{
			token:    "adora/6ba01xxx",
			expected: "GoogleLogin auth=adora/6ba01xxx",
		},
		{
			token:    "GoogleLogin auth=adora/6ba01xxx",
			expected: "GoogleLogin auth=adora/6ba01xxx",
		},
		{
			token:    "  adora/6ba01xxx  ",
			expected: "GoogleLogin auth=adora/6ba01xxx",
		},
	}

	for _, tt := range tests {
		c := NewClient("https://rss.lila.network", tt.token, nil)
		if got := c.buildAuthHeader(); got != tt.expected {
			t.Errorf("buildAuthHeader() = %q, want %q", got, tt.expected)
		}
	}
}

func TestClient_Login(t *testing.T) {
	t.Run("successful login", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/greader.php/accounts/ClientLogin" {
				http.NotFound(w, r)
				return
			}
			if r.Method != http.MethodPost {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Bad request", http.StatusBadRequest)
				return
			}
			if r.FormValue("Email") != "testuser" || r.FormValue("Passwd") != "secretpass" {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			responseBody := "SID=testuser/sid123\nLSID=null\nAuth=testuser/6ba01testtoken\n"
			w.Write([]byte(responseBody))
		}))
		defer server.Close()

		client := NewClient(server.URL, "", server.Client())
		err := client.Login(context.Background(), "testuser", "secretpass")
		if err != nil {
			t.Fatalf("unexpected login error: %v", err)
		}

		if client.AuthToken() != "testuser/6ba01testtoken" {
			t.Errorf("expected AuthToken 'testuser/6ba01testtoken', got '%s'", client.AuthToken())
		}
		if client.buildAuthHeader() != "GoogleLogin auth=testuser/6ba01testtoken" {
			t.Errorf("expected auth header 'GoogleLogin auth=testuser/6ba01testtoken', got '%s'", client.buildAuthHeader())
		}
	})

	t.Run("login failure invalid credentials", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Bad credentials", http.StatusForbidden)
		}))
		defer server.Close()

		client := NewClient(server.URL, "", server.Client())
		err := client.Login(context.Background(), "wronguser", "wrongpass")
		if err == nil {
			t.Fatalf("expected login error on 403 Forbidden, got nil")
		}
	})

	t.Run("login response missing auth token", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("SID=testuser/sid123\nLSID=null\n"))
		}))
		defer server.Close()

		client := NewClient(server.URL, "", server.Client())
		err := client.Login(context.Background(), "testuser", "secretpass")
		if err == nil {
			t.Fatalf("expected error when Auth token missing from response, got nil")
		}
	})
}

func TestClient_Errors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/greader.php/reader/api/0/subscription/list" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/api/greader.php/reader/api/0/stream/contents/feed/99" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("invalid json"))
			return
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token", server.Client())
	ctx := context.Background()

	_, err := client.GetSubscriptions(ctx)
	if err == nil {
		t.Errorf("expected error on 403 Forbidden, got nil")
	}

	_, err = client.GetFeedItems(ctx, "feed/99")
	if err == nil {
		t.Errorf("expected decode error on invalid json, got nil")
	}
}
