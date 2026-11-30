package freshrss

type FreshRSSFeed struct {
	ID           string             `json:"id"`
	Updated      int                `json:"updated"`
	Items        []FreshRSSFeedItem `json:"items"`
	Continuation string             `json:"continuation"`
}

type FreshRSSFeedItem struct {
	ID            string `json:"id"`
	CrawlTimeMsec string `json:"crawlTimeMsec"`
	TimestampUsec string `json:"timestampUsec"`
	Published     int    `json:"published"`
	Title         string `json:"title"`
	Canonical     []struct {
		Href string `json:"href"`
	} `json:"canonical"`
	Alternate []struct {
		Href string `json:"href"`
	} `json:"alternate"`
	Categories []string `json:"categories"`
	Origin     struct {
		StreamID string `json:"streamId"`
		HTMLURL  string `json:"htmlUrl"`
		Title    string `json:"title"`
	} `json:"origin"`
	Summary struct {
		Content string `json:"content"`
	} `json:"summary"`
	Author string `json:"author"`
}

type FreshRSSSubscriptionResponse struct {
	Subscriptions []FreshRSSSubscriptionItem `json:"subscriptions"`
}

type FreshRSSSubscriptionItem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Categories []struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	} `json:"categories"`
	URL          string `json:"url"`
	HTMLURL      string `json:"htmlUrl"`
	IconURL      string `json:"iconUrl"`
	FrssPriority string `json:"frss:priority"`
}
