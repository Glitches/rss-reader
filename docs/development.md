# Development Guide

## Architecture

The RSS reader follows a 3-layer architecture:

1. **Data Layer** (`internal/database/`) - SQLite database with migrations
2. **Service Layer** (`internal/rss/`) - RSS fetching and caching logic
3. **UI Layer** (`internal/ui/`) - Terminal interface using Bubble Tea

## Dependencies

- `github.com/mmcdole/gofeed` - RSS/Atom parsing
- `github.com/charmbracelet/bubbletea` - Terminal UI framework
- `modernc.org/sqlite` - SQLite database driver
- `github.com/dustin/go-humanize` - Time formatting

## Running Tests

```bash
# Unit tests
go test ./...

# Integration tests
go test ./tests -v

# Test coverage
go test -cover ./...
```

## Development Workflow

1. Make changes following the TDD approach
2. Run tests frequently
3. Commit small, focused changes
4. Test the CLI interface manually

## Adding New Features

1. Update data models if needed
2. Add service layer methods
3. Extend UI components
4. Write tests
5. Update documentation

## Project Structure

```
rss-reader/
├── config/           # Configuration files
├── internal/
│   ├── config/       # Configuration management
│   ├── database/     # Database layer
│   ├── models/       # Data models
│   ├── rss/          # RSS service layer
│   └── ui/           # Terminal UI
├── tests/           # Integration tests
├── docs/            # Documentation
└── main.go          # Application entry point
```

## Database Schema

### feeds table
- `id` - Primary key
- `title` - Feed title
- `url` - Feed URL (unique)
- `last_fetched` - Last fetch timestamp
- `active` - Whether feed is active

### items table
- `id` - Primary key
- `feed_id` - Foreign key to feeds
- `title` - Item title
- `link` - Item link
- `description` - Item content/description
- `pub_date` - Publication date
- `guid` - Item GUID (unique per feed)
- `read` - Whether item has been read

## Key Components

### RSS Service (`internal/rss/service.go`)
- Fetches feeds from URLs
- Parses RSS/Atom content
- Caches to database
- Retrieves recent items

### UI Model (`internal/ui/model.go`)
- Bubble Tea model for TUI
- Handles keyboard navigation
- Manages list and article views

### Database Layer (`internal/database/`)
- SQLite connection management
- Database migrations
- Query helpers