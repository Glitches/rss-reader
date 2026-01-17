# RSS Reader CLI Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a terminal-based RSS reader with Vim-style navigation that fetches feeds from a configurable list and displays items in a clean text UI.

**Architecture:** Go application using bubbletea for TUI, SQLite for storage, and gofeed for RSS parsing. Clean separation between UI components, feed management, and data persistence.

**Tech Stack:** Go 1.23+, bubbletea, gofeed, modernc.org/sqlite, lipgloss, slog

### Task 1: Project Setup and Dependencies

**Files:**
- Create: `go.mod`
- Create: `go.sum`
- Create: `sites.json`
- Create: `README.md`

**Step 1: Initialize Go module**

```bash
go mod init rss-reader
```

**Step 2: Add required dependencies**

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
go get github.com/mmcdole/gofeed@latest
go get modernc.org/sqlite@latest
go get github.com/lmittmann/tint@latest
```

**Step 3: Create initial sites.json configuration**

```json
[
  {
    "name": "TechCrunch",
    "url": "https://techcrunch.com/feed/"
  },
  {
    "name": "Hacker News",
    "url": "https://hnrss.org/frontpage"
  }
]
```

**Step 4: Create basic README**

```markdown
# RSS Reader CLI

A terminal-based RSS feed reader with Vim-style navigation.

## Usage

```bash
go run .
```

## Navigation

- `j/k` - Navigate items
- `Enter` - View full content
- `r` - Refresh feeds
- `q` - Quit
```

**Step 5: Commit**

```bash
git add go.mod go.sum sites.json README.md
git commit -m "feat: initialize project structure and dependencies"
```

### Task 2: Database Layer Setup

**Files:**
- Create: `internal/database/models.go`
- Create: `internal/database/database.go`
- Create: `internal/database/migrations.go`
- Test: `internal/database/database_test.go`

**Step 1: Write the failing test for database initialization**

```go
package database

import (
    "testing"
    "os"
    "path/filepath"
)

func TestDatabaseInitialization(t *testing.T) {
    tmpDir := t.TempDir()
    dbPath := filepath.Join(tmpDir, "test.db")
    
    db, err := NewDB(dbPath)
    if err != nil {
        t.Fatalf("Failed to create database: %v", err)
    }
    defer db.Close()
    
    // Verify tables exist
    if err := db.Ping(); err != nil {
        t.Fatalf("Database ping failed: %v", err)
    }
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/database -v
```
Expected: FAIL with "cannot find package"

**Step 3: Create database models**

```go
// internal/database/models.go
package database

import "time"

type Feed struct {
    ID          int       `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    URL         string    `json:"url" db:"url"`
    LastFetched time.Time `json:"last_fetched" db:"last_fetched"`
}

type Item struct {
    ID      int       `json:"id" db:"id"`
    FeedID  int       `json:"feed_id" db:"feed_id"`
    Title   string    `json:"title" db:"title"`
    Link    string    `json:"link" db:"link"`
    Content string    `json:"content" db:"content"`
    PubDate time.Time `json:"pub_date" db:"pub_date"`
    GUID    string    `json:"guid" db:"guid"`
}
```

**Step 4: Create database connection and migrations**

```go
// internal/database/database.go
package database

import (
    "database/sql"
    "fmt"
    "log/slog"
    
    _ "modernc.org/sqlite"
)

type DB struct {
    *sql.DB
    logger *slog.Logger
}

func NewDB(dbPath string) (*DB, error) {
    db, err := sql.Open("sqlite", dbPath)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }
    
    logger := slog.Default()
    database := &DB{DB: db, logger: logger}
    
    if err := database.migrate(); err != nil {
        return nil, fmt.Errorf("failed to migrate database: %w", err)
    }
    
    return database, nil
}

// internal/database/migrations.go
package database

import (
    "fmt"
)

func (db *DB) migrate() error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS feeds (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL,
            url TEXT UNIQUE NOT NULL,
            last_fetched DATETIME
        )`,
        `CREATE TABLE IF NOT EXISTS items (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            feed_id INTEGER NOT NULL,
            title TEXT NOT NULL,
            link TEXT,
            content TEXT,
            pub_date DATETIME,
            guid TEXT UNIQUE,
            FOREIGN KEY (feed_id) REFERENCES feeds (id)
        )`,
        `CREATE INDEX IF NOT EXISTS idx_items_feed_id ON items(feed_id)`,
        `CREATE INDEX IF NOT EXISTS idx_items_pub_date ON items(pub_date DESC)`,
    }
    
    for _, query := range queries {
        if _, err := db.Exec(query); err != nil {
            return fmt.Errorf("failed to execute migration query: %w", err)
        }
    }
    
    return nil
}
```

**Step 5: Run test to verify it passes**

```bash
go test ./internal/database -v
```
Expected: PASS

**Step 6: Commit**

```bash
git add internal/database/
git commit -m "feat: implement database layer with SQLite"
```

### Task 3: Configuration Management

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`
- Modify: `sites.json` (move to config directory)

**Step 1: Write the failing test for configuration loading**

```go
package config

import (
    "testing"
    "os"
    "path/filepath"
)

func TestLoadSitesConfig(t *testing.T) {
    tmpDir := t.TempDir()
    configPath := filepath.Join(tmpDir, "sites.json")
    
    configContent := `[
  {
    "name": "Test Feed",
    "url": "https://example.com/feed.xml"
  }
]`
    
    if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
        t.Fatalf("Failed to write test config: %v", err)
    }
    
    feeds, err := LoadSites(configPath)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }
    
    if len(feeds) != 1 {
        t.Fatalf("Expected 1 feed, got %d", len(feeds))
    }
    
    if feeds[0].Name != "Test Feed" {
        t.Fatalf("Expected feed name 'Test Feed', got '%s'", feeds[0].Name)
    }
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/config -v
```
Expected: FAIL with "cannot find package"

**Step 3: Implement configuration loading**

```go
// internal/config/config.go
package config

import (
    "encoding/json"
    "fmt"
    "os"
)

type SiteConfig struct {
    Name string `json:"name"`
    URL  string `json:"url"`
}

func LoadSites(configPath string) ([]SiteConfig, error) {
    data, err := os.ReadFile(configPath)
    if err != nil {
        return nil, fmt.Errorf("failed to read config file: %w", err)
    }
    
    var sites []SiteConfig
    if err := json.Unmarshal(data, &sites); err != nil {
        return nil, fmt.Errorf("failed to parse config file: %w", err)
    }
    
    return sites, nil
}
```

**Step 4: Move and update sites.json**

```bash
mkdir -p config
mv sites.json config/
```

**Step 5: Run test to verify it passes**

```bash
go test ./internal/config -v
```
Expected: PASS

**Step 6: Commit**

```bash
git add internal/config/ config/sites.json
git commit -m "feat: implement configuration management"
```

### Task 4: Feed Fetching and Parsing

**Files:**
- Create: `internal/feeds/fetcher.go`
- Create: `internal/feeds/parser.go`
- Create: `internal/feeds/fetcher_test.go`

**Step 1: Write the failing test for feed fetching**

```go
package feeds

import (
    "testing"
    "time"
)

func TestFeedParsing(t *testing.T) {
    // Test with actual RSS content (small sample)
    rssContent := `<?xml version="1.0" encoding="UTF-8"?>
    <rss version="2.0">
    <channel>
        <title>Test Feed</title>
        <item>
            <title>Test Item</title>
            <link>https://example.com/item1</link>
            <description>Test description</description>
            <pubDate>Mon, 01 Jan 2024 00:00:00 GMT</pubDate>
        </item>
    </channel>
    </rss>`
    
    parser := NewParser()
    feed, err := parser.ParseRSS([]byte(rssContent))
    if err != nil {
        t.Fatalf("Failed to parse RSS: %v", err)
    }
    
    if len(feed.Items) != 1 {
        t.Fatalf("Expected 1 item, got %d", len(feed.Items))
    }
    
    if feed.Items[0].Title != "Test Item" {
        t.Fatalf("Expected title 'Test Item', got '%s'", feed.Items[0].Title)
    }
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/feeds -v
```
Expected: FAIL with "cannot find package"

**Step 3: Implement feed fetching and parsing**

```go
// internal/feeds/fetcher.go
package feeds

import (
    "context"
    "fmt"
    "log/slog"
    "net/http"
    "time"
    
    "github.com/mmcdole/gofeed"
)

type Fetcher struct {
    client  *http.Client
    logger  *slog.Logger
    timeout time.Duration
}

func NewFetcher() *Fetcher {
    return &Fetcher{
        client: &http.Client{
            Timeout: 30 * time.Second,
        },
        logger:  slog.Default(),
        timeout: 30 * time.Second,
    }
}

func (f *Fetcher) FetchFeed(ctx context.Context, url string) (*gofeed.Feed, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }
    
    resp, err := f.client.Do(req)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch feed: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
    }
    
    parser := gofeed.NewParser()
    feed, err := parser.Parse(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to parse feed: %w", err)
    }
    
    return feed, nil
}

// internal/feeds/parser.go
package feeds

import (
    "database/sql/driver"
    "encoding/json"
    "time"
    
    "github.com/mmcdole/gofeed"
    "rss-reader/internal/database"
)

type ParsedFeed struct {
    Name  string
    URL   string
    Items []ParsedItem
}

type ParsedItem struct {
    Title   string
    Link    string
    Content string
    PubDate time.Time
    GUID    string
}

func NewParser() *Parser {
    return &Parser{}
}

type Parser struct{}

func (p *Parser) ParseRSS(data []byte) (*ParsedFeed, error) {
    parser := gofeed.NewParser()
    feed, err := parser.ParseString(string(data))
    if err != nil {
        return nil, err
    }
    
    parsed := &ParsedFeed{
        Name:  feed.Title,
        Items: make([]ParsedItem, 0, len(feed.Items)),
    }
    
    for _, item := range feed.Items {
        content := item.Description
        if item.Content != "" {
            content = item.Content
        }
        
        pubDate := time.Now()
        if item.PublishedParsed != nil {
            pubDate = *item.PublishedParsed
        }
        
        guid := item.GUID
        if guid == "" {
            guid = item.Link
        }
        
        parsed.Items = append(parsed.Items, ParsedItem{
            Title:   item.Title,
            Link:    item.Link,
            Content: content,
            PubDate: pubDate,
            GUID:    guid,
        })
    }
    
    return parsed, nil
}
```

**Step 4: Run test to verify it passes**

```bash
go test ./internal/feeds -v
```
Expected: PASS

**Step 5: Commit**

```bash
git add internal/feeds/
git commit -m "feat: implement feed fetching and parsing"
```

### Task 5: TUI Framework Setup

**Files:**
- Create: `internal/tui/models.go`
- Create: `internal/tui/styles.go`
- Create: `main.go`

**Step 1: Write the failing test for model creation**

```go
package tui

import (
    "testing"
    "time"
)

func TestNewModel(t *testing.T) {
    model := NewModel()
    
    if model.SelectedItem() != 0 {
        t.Fatalf("Expected initial selected item to be 0, got %d", model.SelectedItem())
    }
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/tui -v
```
Expected: FAIL with "cannot find package"

**Step 3: Implement basic TUI models and styles**

```go
// internal/tui/models.go
package tui

import (
    "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
    "rss-reader/internal/database"
)

type Model struct {
    items       []database.Item
    selected    int
    showDetail  bool
    fetching    bool
    lastUpdate  time.Time
    error       error
    styles      *Styles
}

func NewModel() *Model {
    return &Model{
        items:      make([]database.Item, 0),
        selected:   0,
        showDetail: false,
        fetching:   false,
        styles:     NewStyles(),
    }
}

func (m *Model) SelectedItem() int {
    return m.selected
}

func (m *Model) Init() tea.Cmd {
    return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        return m.handleKeyMsg(msg)
    case tea.WindowSizeMsg:
        return m, nil
    default:
        return m, nil
    }
}

func (m *Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    switch msg.String() {
    case "q", "ctrl+c":
        return m, tea.Quit
    case "j", "down":
        if m.selected < len(m.items)-1 {
            m.selected++
        }
    case "k", "up":
        if m.selected > 0 {
            m.selected--
        }
    case "enter":
        if len(m.items) > 0 {
            m.showDetail = !m.showDetail
        }
    }
    return m, nil
}

func (m *Model) View() string {
    if m.error != nil {
        return m.styles.error.Render("Error: " + m.error.Error())
    }
    
    if len(m.items) == 0 {
        return m.styles.header.Render("RSS Reader") + "\n" +
               m.styles.faint.Render("No items found. Press 'r' to refresh feeds.")
    }
    
    if m.showDetail {
        return m.renderDetailView()
    }
    
    return m.renderListView()
}

func (m *Model) renderListView() string {
    var content string
    content += m.styles.header.Render("RSS Reader") + "\n\n"
    
    for i, item := range m.items {
        prefix := " "
        if i == m.selected {
            prefix = ">"
        }
        
        title := item.Title
        if i == m.selected {
            title = m.styles.selected.Render(title)
        }
        
        content += prefix + " " + title + "\n"
    }
    
    content += "\n" + m.styles.help.Render("j/k: Navigate | Enter: View | r: Refresh | q: Quit")
    return content
}

func (m *Model) renderDetailView() string {
    if len(m.items) == 0 {
        return m.renderListView()
    }
    
    item := m.items[m.selected]
    content := m.styles.header.Render(item.Title) + "\n\n"
    content += m.styles.faint.Render(item.PubDate.Format("2006-01-02 15:04")) + "\n\n"
    content += item.Content + "\n\n"
    content += m.styles.help.Render("Enter: Back | q: Quit")
    
    return content
}

// internal/tui/styles.go
package tui

import (
    "github.com/charmbracelet/lipgloss"
)

type Styles struct {
    header   lipgloss.Style
    selected lipgloss.Style
    error    lipgloss.Style
    help     lipgloss.Style
    faint    lipgloss.Style
}

func NewStyles() *Styles {
    return &Styles{
        header: lipgloss.NewStyle().
            Bold(true).
            Foreground(lipgloss.Color("62")),
        selected: lipgloss.NewStyle().
            Bold(true).
            Foreground(lipgloss.Color("212")),
        error: lipgloss.NewStyle().
            Bold(true).
            Foreground(lipgloss.Color("196")),
        help: lipgloss.NewStyle().
            Faint(true).
            Foreground(lipgloss.Color("241")),
        faint: lipgloss.NewStyle().
            Faint(true),
    }
}
```

**Step 4: Create main.go**

```go
package main

import (
    "os"
    
    "github.com/charmbracelet/bubbletea/tea"
    "rss-reader/internal/tui"
)

func main() {
    model := tui.NewModel()
    program := tea.NewProgram(model)
    
    if _, err := program.Run(); err != nil {
        tea.Fatalf("Error running program: %v", err)
    }
}
```

**Step 5: Run test to verify it passes**

```bash
go test ./internal/tui -v
```
Expected: PASS

**Step 6: Test the basic TUI**

```bash
go run .
```
Expected: Shows empty RSS reader interface

**Step 7: Commit**

```bash
git add internal/tui/ main.go
git commit -m "feat: implement basic TUI framework"
```

### Task 6: Integration and Feed Management

**Files:**
- Create: `internal/app/app.go`
- Modify: `main.go`
- Create: `internal/app/app_test.go`

**Step 1: Write the failing test for app integration**

```go
package app

import (
    "testing"
    "rss-reader/internal/config"
    "rss-reader/internal/database"
)

func TestAppInitialization(t *testing.T) {
    tmpDir := t.TempDir()
    dbPath := tmpDir + "/test.db"
    configPath := tmpDir + "/sites.json"
    
    // Create test config
    configContent := `[{"name": "Test", "url": "https://example.com/feed"}]`
    if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }
    
    app, err := New(dbPath, configPath)
    if err != nil {
        t.Fatalf("Failed to create app: %v", err)
    }
    
    if app.DB() == nil {
        t.Fatalf("Database not initialized")
    }
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./internal/app -v
```
Expected: FAIL with "cannot find package"

**Step 3: Implement application integration layer**

```go
// internal/app/app.go
package app

import (
    "context"
    "fmt"
    "log/slog"
    "os"
    "path/filepath"
    "time"
    
    "rss-reader/internal/config"
    "rss-reader/internal/database"
    "rss-reader/internal/feeds"
    "rss-reader/internal/tui"
)

type App struct {
    db       *database.DB
    fetcher  *feeds.Fetcher
    logger   *slog.Logger
    config   string
}

func New(dbPath, configPath string) (*App, error) {
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    
    db, err := database.NewDB(dbPath)
    if err != nil {
        return nil, fmt.Errorf("failed to initialize database: %w", err)
    }
    
    fetcher := feeds.NewFetcher()
    
    app := &App{
        db:      db,
        fetcher: fetcher,
        logger:  logger,
        config:  configPath,
    }
    
    return app, nil
}

func (a *App) DB() *database.DB {
    return a.db
}

func (a *App) RefreshFeeds(ctx context.Context) error {
    sites, err := config.LoadSites(a.config)
    if err != nil {
        return fmt.Errorf("failed to load config: %w", err)
    }
    
    for _, site := range sites {
        feed, err := a.fetcher.FetchFeed(ctx, site.URL)
        if err != nil {
            a.logger.Warn("Failed to fetch feed", "site", site.Name, "error", err)
            continue
        }
        
        // Save feed and items to database
        if err := a.saveFeed(site, feed); err != nil {
            a.logger.Warn("Failed to save feed", "site", site.Name, "error", err)
        }
    }
    
    return nil
}

func (a *App) saveFeed(site config.SiteConfig, feed *feeds.Feed) error {
    // Implementation to save feed and items to database
    // This would involve upserting the feed and items
    return nil
}

func (a *App) GetItems() ([]database.Item, error) {
    query := `SELECT id, feed_id, title, link, content, pub_date, guid 
              FROM items ORDER BY pub_date DESC LIMIT 50`
    
    rows, err := a.db.Query(query)
    if err != nil {
        return nil, fmt.Errorf("failed to query items: %w", err)
    }
    defer rows.Close()
    
    var items []database.Item
    for rows.Next() {
        var item database.Item
        if err := rows.Scan(&item.ID, &item.FeedID, &item.Title, &item.Link, 
                            &item.Content, &item.PubDate, &item.GUID); err != nil {
            return nil, fmt.Errorf("failed to scan item: %w", err)
        }
        items = append(items, item)
    }
    
    return items, nil
}

func (a *App) Run() error {
    // Initial refresh
    ctx := context.Background()
    if err := a.RefreshFeeds(ctx); err != nil {
        a.logger.Warn("Initial refresh failed", "error", err)
    }
    
    // Get items for TUI
    items, err := a.GetItems()
    if err != nil {
        return fmt.Errorf("failed to get items: %w", err)
    }
    
    // Create and run TUI
    model := tui.NewModel()
    // Pass items to model (need to update tui.Model to accept items)
    
    // This needs more implementation for full integration
    return nil
}
```

**Step 4: Update main.go to use app**

```go
package main

import (
    "log"
    "os"
    "path/filepath"
    
    tea "github.com/charmbracelet/bubbletea"
    "rss-reader/internal/app"
    "rss-reader/internal/tui"
)

func main() {
    homeDir, err := os.UserHomeDir()
    if err != nil {
        log.Fatalf("Failed to get home directory: %v", err)
    }
    
    appDir := filepath.Join(homeDir, ".config", "rss-reader")
    if err := os.MkdirAll(appDir, 0755); err != nil {
        log.Fatalf("Failed to create app directory: %v", err)
    }
    
    dbPath := filepath.Join(appDir, "feeds.db")
    configPath := filepath.Join(appDir, "sites.json")
    
    // Copy default config if it doesn't exist
    if _, err := os.Stat(configPath); os.IsNotExist(err) {
        // Copy config/sites.json to appDir/sites.json
        // Implementation needed
    }
    
    application, err := app.New(dbPath, configPath)
    if err != nil {
        log.Fatalf("Failed to create application: %v", err)
    }
    
    // Initial feed refresh
    ctx := context.Background()
    if err := application.RefreshFeeds(ctx); err != nil {
        log.Printf("Warning: Failed to refresh feeds: %v", err)
    }
    
    // Get items and start TUI
    items, err := application.GetItems()
    if err != nil {
        log.Fatalf("Failed to get items: %v", err)
    }
    
    model := tui.NewModelWithItems(items)
    program := tea.NewProgram(model)
    
    if _, err := program.Run(); err != nil {
        log.Fatalf("Error running program: %v", err)
    }
}
```

**Step 5: Run test to verify it passes**

```bash
go test ./internal/app -v
```
Expected: PASS (may need adjustments)

**Step 6: Test the full application**

```bash
go run .
```
Expected: Shows RSS reader with loaded feeds

**Step 7: Commit**

```bash
git add internal/app/ main.go
git commit -m "feat: integrate application components"
```

### Task 7: Final Polish and Error Handling

**Files:**
- Modify: `internal/tui/models.go` (add refresh command)
- Modify: `internal/app/app.go` (improve error handling)
- Create: `internal/app/app_test.go` (add integration tests)
- Update: `README.md` (add full usage instructions)

**Step 1: Add refresh functionality to TUI**

```go
// Add to handleKeyMsg in internal/tui/models.go
case "r":
    if !m.fetching {
        m.fetching = true
        return m, func() tea.Msg {
            // This would trigger a refresh
            return RefreshMsg{}
        }
    }
```

**Step 2: Improve error handling and logging**

**Step 3: Add comprehensive integration tests**

**Step 4: Update documentation**

**Step 5: Final integration testing**

**Step 6: Commit**

```bash
git add .
git commit -m "feat: complete RSS reader with refresh and error handling"
```

## Implementation Order

This plan builds the RSS reader incrementally:
1. Project setup and dependencies
2. Database foundation 
3. Configuration management
4. Feed fetching/parsing
5. TUI framework
6. Application integration
7. Polish and final features

Each task includes TDD approach with failing tests first, minimal implementation, and verification.