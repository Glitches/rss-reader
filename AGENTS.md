# RSS Reader - Agent Guide

This guide is for agentic coding assistants working on the RSS reader codebase.

## General Principles

### Use Latest Go Versions
- Target Go 1.21+ for latest standard library features
- Use `go.mod` with `go 1.24.0` or later
- Stay updated on Go releases: https://go.dev/doc/devel/release

### DRY (Don't Repeat Yourself)
- Extract repeated logic into functions
- Use constants for magic numbers and strings
- Create shared utilities in appropriate packages
- Use generics for type-safe reusable code when appropriate
- Avoid copy-paste: refactor common patterns into helpers

### TDD (Test-Driven Development)
Follow red-green testing cycle:
1. **Red**: Write a failing test first
2. **Green**: Write minimal code to make it pass
3. **Refactor**: Improve code while keeping tests green

```go
func TestAddFeed(t *testing.T) {
    // RED: Write failing test
    db := setupTestDB(t)
    defer db.Close()
    
    feed := &models.Feed{Title: "Test", URL: "https://test.com"}
    err := db.SaveFeed(feed)
    
    // GREEN: Implement minimal code
    assert.NoError(t, err)
    assert.Greater(t, feed.ID, 0)
    
    // REFACTOR: Extract helpers if repeated
}
```

- Write tests before implementation
- Each test should verify one behavior
- Use table-driven tests for multiple scenarios
- Mock external dependencies
- Aim for meaningful test names: `TestXxx_YieldsZzz`

## Build & Test Commands

```bash
# Build the application
go build -o rss-reader

# Run the application
go run .
# or
./rss-reader

# Install/update dependencies
go mod tidy

# Run all tests
go test ./...

# Run tests in specific package
go test ./internal/database

# Run specific test function
go test -run TestDatabaseInitialization ./internal/database
go test -run TestLoadInitialItems .

# Run tests with verbose output
go test -v ./...

# Run integration tests
go test ./tests -v

# Generate test coverage report
go test -cover ./...

# Format code
gofmt -w .

# Run linter (if installed)
golangci-lint run
```

## Project Architecture

```
rss-reader/
├── config/           # Configuration files (JSON)
├── internal/
│   ├── config/       # Configuration management (config.go, config_test.go)
│   ├── database/     # SQLite database layer (database.go, database_test.go, migrations.go, migrations_test.go, models.go)
│   ├── models/       # Data models (feed.go, feed_test.go, item.go)
│   ├── rss/          # RSS fetching and caching service (service.go, service_test.go)
│   └── ui/           # Terminal UI (Bubble Tea) (model.go, model_test.go, list_view.go, article_view.go)
├── tests/            # Integration tests (integration_test.go)
├── docs/             # Documentation
├── main.go           # Application entry point
└── main_test.go      # Main package tests
```

## Code Style Guidelines

### Imports

Order imports by type with blank lines between groups:
1. Standard library (`time`, `fmt`, `database/sql`, `log`, `net/http`)
2. Third-party packages (`github.com/charmbracelet/bubbletea`, `github.com/mmcdole/gofeed`)
3. Internal packages (`rss-reader/internal/config`, `rss-reader/internal/models`)

```go
import (
    "database/sql"
    "fmt"
    "log"
    "time"

    "github.com/charmbracelet/bubbletea"
    "github.com/mmcdole/gofeed"

    "rss-reader/internal/config"
    "rss-reader/internal/models"
)
```

### Formatting

- Use `gofmt` formatting (run `gofmt -w .`)
- 4-space indentation (tab characters)
- Struct tags on same line for simple structs, multi-line for complex ones
- Functions under 20 lines preferred, split if longer
- No trailing whitespace

### Types & Structs

- Use struct tags for both JSON and database: `` `json:"field_name" db:"field_name"` ``
- Pointer types for optional fields (e.g., `*time.Time` for nullable timestamps)
- Boolean defaults: `Active: true`, `Read: false`
- Interface type for errors, concrete types for models

```go
type Feed struct {
    ID          int        `json:"id" db:"id"`
    Title       string     `json:"title" db:"title"`
    URL         string     `json:"url" db:"url"`
    LastFetched *time.Time `json:"last_fetched" db:"last_fetched"`
    Active      bool       `json:"active" db:"active"`
}
```

### Naming Conventions

**Package names**: lowercase, single word (`database`, `rss`, `config`, `models`, `ui`)

**Exported**: PascalCase (`NewModel()`, `FetchFeed()`, `SaveItems()`, `GetFeedID()`)

**Unexported**: camelCase (`defaultStyles()`, `handleKeyMsg()`, `currentView`, `styles`)

**Methods**: Use value receiver for methods that don't modify struct (`func (m Model) View()`), pointer receiver only when mutation is needed

**Test files**: `{filename}_test.go`

**Test functions**: `Test{FunctionName}` (e.g., `TestDatabaseInitialization`)

**Test locations**: Unit tests alongside source files (`internal/*/*_test.go`), integration tests in `tests/` directory

### Error Handling

- Always check and handle errors from database operations
- Use `fmt.Errorf()` with `%w` verb for error wrapping
- Log errors with context: `log.Printf("Failed to fetch feed %s: %v", feedConfig.Title, err)`
- Return wrapped errors for caller context
- Use `t.Fatalf()` for setup errors in tests, `t.Errorf()` for test failures
- Continue processing individual items in loops even if one fails

### Functions

- Constructor functions named `NewTypeName()` (e.g., `NewService()`, `NewModel()`)
- Service methods: verb-based (e.g., `FetchFeed()`, `SaveItems()`, `GetRecentItems()`)
- Return multiple values: `(result, error)` pattern
- Context parameter as first argument for long-running operations

### Database

- Use `INSERT OR REPLACE` for upserts in feeds
- Use `INSERT OR IGNORE` for items to prevent duplicates
- Use parameterized queries (never string concatenation)
- Always use `defer rows.Close()` for query results
- Use indexes for common query patterns (pub_date, feed_id)
- Enable foreign keys: `PRAGMA foreign_keys = ON`

### Testing

- Use `t.TempDir()` for temporary file/directory creation
- Close database connections in `defer`
- Test both success and error paths
- Use subtests with `t.Run()` for related test cases
- Use `:memory:` for in-memory databases where appropriate
- Verify constraints (unique, foreign key) in tests
- Test file examples: `database_test.go`, `service_test.go`, `model_test.go`, `integration_test.go`

### UI Layer (Bubble Tea)

- Model struct implements `tea.Model` interface
- Three required methods: `Init()`, `Update()`, `View()`
- Use type assertions in message handling: `switch msg := msg.(type)`
- Return `(tea.Model, tea.Cmd)` from Update methods
- Use `tea.Quit` for graceful shutdown
- Private fields for UI state (e.g., `currentView`, `styles`)

### Configuration

- Configuration files in JSON format
- Default path: `config/feeds.json`
- Use `filepath.Abs()` for relative paths
- Provide sensible defaults in config struct

## Key Patterns

**RSS Service Pattern**:
1. Fetch from network (with timeout)
2. Parse using gofeed parser
3. Convert to internal models
4. Save to database
5. Return from database for display

**Database Migration Pattern**:
- Use `CREATE TABLE IF NOT EXISTS` for tables
- Use `CREATE INDEX IF NOT EXISTS` for indexes
- All migrations in `RunMigrations()` function
- Log completion message

**Test Setup Pattern**:
```go
func TestXxx(t *testing.T) {
    tmpDir := t.TempDir()
    db, err := database.NewDB(filepath.Join(tmpDir, "test.db"))
    if err != nil {
        t.Fatalf("Failed to setup: %v", err)
    }
    defer db.Close()
    // test code
}
```

## Dependencies

- `github.com/mmcdole/gofeed` - RSS/Atom parsing
- `github.com/charmbracelet/bubbletea` - Terminal UI framework
- `github.com/charmbracelet/lipgloss` - Terminal styling
- `modernc.org/sqlite` - SQLite database driver
- `github.com/dustin/go-humanize` - Time formatting
- `github.com/google/uuid` - UUID generation
- `github.com/mattn/go-runewidth` - Unicode string width calculation

## Common Gotchas

- Database queries may fail silently - always check errors
- RSS feeds may not have GUIDs - handle nil/empty GUIDs
- Network timeouts - always set timeout on HTTP clients
- Duplicate items - use `INSERT OR IGNORE` with unique constraint
- Timezones - be consistent with time.Time handling
- Context cancellation - use `ctx` for long operations
