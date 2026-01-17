# RSS Reader CLI

A terminal-based RSS feed reader with SQLite caching and interactive navigation.

## Features

- Fetch and display RSS/Atom feeds from multiple sources
- SQLite database for local caching
- Terminal interface with vim-style navigation (j/k)
- Article viewer with formatted content
- Automatic feed refresh with configurable intervals
- Offline reading capability

## Prerequisites

- Go 1.24 or later
- Git

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd rss-reader
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the binary:
```bash
go build -o rss-reader
```

## Usage

```bash
go run .
```

or if built:

```bash
./rss-reader
```

## Navigation

- `j/k` or `↑/↓` - Navigate items
- `Enter` - View full content of selected item
- `r` - Refresh feeds from sources
- `q` - Quit application

## Configuration

Edit `config/feeds.json` to add or modify RSS sources:

```json
{
  "feeds": [
    {
      "title": "Feed Name",
      "url": "https://example.com/feed.xml"
    }
  ],
  "settings": {
    "refresh_interval_minutes": 30,
    "max_items_per_feed": 50
  }
}
```

## Development

See [Development Guide](docs/development.md) for development setup and contributing.

### Running Tests

```bash
# Unit tests
go test ./...

# Integration tests
go test ./tests -v

# Test coverage
go test -cover ./...
```