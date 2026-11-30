# FreshRSS Keyword Notifier

A Go command-line tool that checks FreshRSS subscriptions for unread articles matching configurable category and keyword filters.

The tool lists matching article titles by feed name. It searches both article titles and summary content, performs case-insensitive matching, and excludes articles marked as read.

## Features

- Authenticates with a FreshRSS API token or username and password
- Filters subscriptions by category label or category ID
- Searches article titles and summary content for keywords
- Reports only unread matching articles
- Case-insensitive category and keyword matching
- Matches all categories or keywords when their configuration is omitted
- Uses FreshRSS's Google Reader-compatible API

## Requirements

- Go 1.26.5 or later
- A reachable FreshRSS instance
- Either:
  - A FreshRSS API token, or
  - A FreshRSS username and password

## Installation

```sh
git clone https://github.com/lila-network/freshrss-keyword-notifier.git
cd freshrss-keyword-notifier
go mod download
```

Build the executable:

```sh
go build -o bin/freshrss-keyword-notifier main.go
```

Or, with [Task](https://taskfile.dev/) installed:

```sh
task build
```

The binary is written to `bin/freshrss-keyword-notifier`.

## Configuration

Configuration is read from environment variables.

| Variable | Required | Description |
| --- | --- | --- |
| `FRESHRSS_URL` | Yes | Base URL of your FreshRSS instance, for example `https://rss.example.com` |
| `FRESHRSS_API_TOKEN` | One authentication method | FreshRSS API token. Takes precedence over username/password authentication |
| `FRESHRSS_USER` | One authentication method | FreshRSS username, used only when no API token is configured |
| `FRESHRSS_PASSWORD` | One authentication method | FreshRSS password, used only when no API token is configured |
| `ALERT_CATEGORIES` | No | Comma-separated subscription category labels or IDs |
| `ALERT_KEYWORDS` | No | Comma-separated keywords to match in titles or summaries |
| `DISCORD_HOOK_URL` | No | Reserved for future Discord notifications; not currently used |

Leave `ALERT_CATEGORIES` or `ALERT_KEYWORDS` unset to match all values for that filter.

Example:

```sh
export FRESHRSS_URL="https://rss.example.com"
export FRESHRSS_API_TOKEN="your-api-token"
export ALERT_CATEGORIES="Application Releases,Security News"
export ALERT_KEYWORDS="release,security,cve"
```

Password authentication alternative:

```sh
export FRESHRSS_URL="https://rss.example.com"
export FRESHRSS_USER="your-username"
export FRESHRSS_PASSWORD="your-password"
unset FRESHRSS_API_TOKEN
```

If `FRESHRSS_URL` does not already end in `/api/greader.php`, the application adds it automatically.

## Usage

Run directly:

```sh
go run main.go
```

Or run the built binary:

```sh
./bin/freshrss-keyword-notifier
```

Example output:

```text
Feed: Application Releases
  - FreshRSS 1.25.0
  - Authentik 2026.8.0
```

No output is printed for feeds that have no unread items matching the configured filters.

## Filtering Behavior

- Categories are matched against both a subscription category's label and ID.
- Keywords are matched against the item title and summary content.
- Matching is case-insensitive.
- An item is unread unless it contains `user/-/state/com.google/read` in its categories.
- Category and keyword lists are OR-matched: one matching category or keyword is enough.
- Empty or whitespace-only values are ignored.

## Development

Run the test suite:

```sh
go test -v -race ./...
```

Format and check the project:

```sh
go fmt ./...
go vet ./...
```

Available Taskfile commands:

| Command | Description |
| --- | --- |
| `task build` | Build the binary into `bin/` |
| `task run` | Run the application with `go run` |
| `task test` | Run tests with the race detector |
| `task test:coverage` | Run tests and print coverage by function |
| `task test:coverage:html` | Generate and open an HTML coverage report |
| `task lint` | Run `go vet` and `golangci-lint` when available |
| `task fmt` | Format Go source files |
| `task tidy` | Tidy and verify Go modules |
| `task clean` | Remove build artifacts and coverage files |
| `task check` | Run formatting, linting, and tests |

## Project Structure

```text
.
├── main.go                         # Application entry point
├── internal/
│   ├── config/                     # Environment configuration loading
│   └── freshrss/                   # FreshRSS API client and matching service
├── examples/                       # Example FreshRSS API responses
├── Taskfile.yml                    # Development and build tasks
├── go.mod
└── LICENSE
```

## License

MIT. See [LICENSE](LICENSE).
