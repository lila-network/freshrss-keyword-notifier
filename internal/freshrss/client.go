package freshrss

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiToken   string
	httpClient *http.Client
}

func NewClient(baseURL, apiToken string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	cleanBaseURL := strings.TrimRight(baseURL, "/")
	if !strings.HasSuffix(cleanBaseURL, "/api/greader.php") {
		cleanBaseURL = cleanBaseURL + "/api/greader.php"
	}

	return &Client{
		baseURL:    cleanBaseURL,
		apiToken:   apiToken,
		httpClient: httpClient,
	}
}

func (c *Client) AuthToken() string {
	return c.apiToken
}

func (c *Client) SetAuthToken(token string) {
	c.apiToken = token
}

func (c *Client) Login(ctx context.Context, user, password string) error {
	data := url.Values{}
	data.Set("Email", user)
	data.Set("Passwd", password)

	reqURL := fmt.Sprintf("%s/accounts/ClientLogin", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute login request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read login response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login request returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	for _, line := range strings.Split(string(bodyBytes), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Auth=") {
			token := strings.TrimSpace(strings.TrimPrefix(line, "Auth="))
			if token != "" {
				c.apiToken = token
				return nil
			}
		}
	}

	return fmt.Errorf("auth token not found in login response: %s", string(bodyBytes))
}

func (c *Client) buildAuthHeader() string {
	token := strings.TrimSpace(c.apiToken)
	if strings.HasPrefix(strings.ToLower(token), "googlelogin ") {
		return token
	}
	return "GoogleLogin auth=" + token
}

func (c *Client) GetSubscriptions(ctx context.Context) ([]FreshRSSSubscriptionItem, error) {
	reqURL := fmt.Sprintf("%s/reader/api/0/subscription/list?output=json", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create subscription list request: %w", err)
	}

	req.Header.Set("Authorization", c.buildAuthHeader())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute subscription list request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("subscription list request returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var subResp FreshRSSSubscriptionResponse
	if err := json.NewDecoder(resp.Body).Decode(&subResp); err != nil {
		return nil, fmt.Errorf("failed to decode subscription list response: %w", err)
	}

	return subResp.Subscriptions, nil
}

func (c *Client) GetFeedItems(ctx context.Context, feedID string) (*FreshRSSFeed, error) {
	cleanFeedID := strings.TrimPrefix(feedID, "/")

	reqURL := fmt.Sprintf("%s/reader/api/0/stream/contents/%s", c.baseURL, cleanFeedID)
	parsedURL, err := url.Parse(reqURL)
	if err != nil {
		return nil, fmt.Errorf("invalid feed URL: %w", err)
	}

	query := parsedURL.Query()
	query.Set("output", "json")
	parsedURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create feed items request: %w", err)
	}

	req.Header.Set("Authorization", c.buildAuthHeader())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute feed items request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("feed items request for %s returned status %d: %s", feedID, resp.StatusCode, string(bodyBytes))
	}

	var feed FreshRSSFeed
	if err := json.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, fmt.Errorf("failed to decode feed items response: %w", err)
	}

	return &feed, nil
}
