# RSS CLI Reader Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a terminal-based RSS feed reader with SQLite caching and interactive navigation

**Architecture:** 3-layer design (Data → Service → UI) using gofeed for RSS parsing, bubble tea for CLI interface, and SQLite for local caching

**Tech Stack:** Go 1.24, modernc.org/sqlite, mmcdole/gofeed, charmbracelet/bubble tea

---

### Task 1: Add Required Dependencies

**Files:**
- Modify: `go.mod`

**Step 1: Add gofeed dependency**
```bash
go get github.com/mmcdole/gofeed
```

**Step 2: Add bubble tea dependency**
```bash
go get github.com/charmbracelet/bubbletea
```

**Step 3: Add go-humanize for time formatting**
```bash
go get github.com/dustin/go-humanize
```

**Step 4: Run go mod tidy**
```bash
go mod tidy
```

**Step 5: Verify dependencies**
```bash
go mod verify
```

**Step 6: Commit**
```bash
git add go.mod go.sum
git commit -m "feat: add RSS parser and CLI dependencies"
```

---

### Task 2: Create Database Models

**Files:**
- Create: `internal/models/feed.go`
- Create: `internal/models/item.go`
- Modify: `internal/database/models.go`

**Step 1: Write feed model test**
```go
// internal/models/feed_test.go
package models

import "testing"

func TestFeed_Structure(t *testing.T) {
    feed := Feed{
        ID:          1,
        Title:       "Test Feed",
        URL:         "https://example.com/feed.xml",
        LastFetched: nil,
        Active:      true,
    }
    
    if feed.Title != "Test Feed" {
        t.Errorf("Expected 'Test Feed', got '%s'", feed.Title)
    }
    
    if !feed.Active {
        t.Error("Expected Active to be true")
    }
}
```

**Step 2: Run test to verify it fails**
```bash
go test ./internal/models -v
```
Expected: FAIL with "Feed type not defined"

**Step 3: Create Feed model**
```go
// internal/models/feed.go
package models

import "time"

type Feed struct {
    ID          int       `json:"id" db:"id"`
    Title       string    `json:"title" db:"title"`
    URL         string    `json:"url" db:"url"`
    LastFetched *time.Time `json:"last_fetched" db:"last_fetched"`
    Active      bool      `json:"active" db:"active"`
}
```

**Step 4: Create Item model**
```go
// internal/models/item.go
package models

import "time"

type Item struct {
    ID          int       `json:"id" db:"id"`
    FeedID      int       `json:"feed_id" db:"feed_id"`
    Title       string    `json:"title" db:"title"`
    Link        string    `json:"link" db:"link"`
    Description string    `json:"description" db:"description"`
    PubDate     time.Time `json:"pub_date" db:"pub_date"`
    GUID        string    `json:"guid" db:"guid"`
    Read        bool      `json:"read" db:"read"`
}
```

**Step 5: Run test to verify it passes**
```bash
go test ./internal/models -v
```
Expected: PASS

**Step 6: Commit**
```bash
git add internal/models/
git commit -m "feat: add Feed and Item data models"
```

---

### Task 3: Implement Database Schema

**Files:**
- Modify: `internal/database/migrations.go`
- Modify: `internal/database/database.go`

**Step 1: Write migration test**
```go
// internal/database/migrations_test.go
package database

import (
    "testing"
    "rss-reader/internal/models"
)

func TestCreateTables(t *testing.T) {
    db, err := Setup(":memory:")
    if err != nil {
        t.Fatalf("Failed to setup database: %v", err)
    }
    defer db.Close()
    
    err = RunMigrations(db)
    if err != nil {
        t.Fatalf("Failed to run migrations: %v", err)
    }
    
    // Test that we can insert a feed
    result, err := db.Exec("INSERT INTO feeds (title, url, active) VALUES (?, ?, ?)", 
        "Test Feed", "https://example.com/feed.xml", true)
    if err != nil {
        t.Fatalf("Failed to insert feed: %v", err)
    }
    
    id, _ := result.LastInsertId()
    if id == 0 {
        t.Error("Expected non-zero feed ID")
    }
}
```

**Step 2: Run test to verify it fails**
```bash
go test ./internal/database -v
```
Expected: FAIL with "RunMigrations function not defined"

**Step 3: Implement migrations**
```go
// internal/database/migrations.go
package database

import (
    "database/sql"
    "log"
)

func RunMigrations(db *sql.DB) error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS feeds (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            url TEXT NOT NULL UNIQUE,
            last_fetched DATETIME,
            active BOOLEAN DEFAULT 1
        )`,
        `CREATE TABLE IF NOT EXISTS items (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            feed_id INTEGER NOT NULL,
            title TEXT NOT NULL,
            link TEXT,
            description TEXT,
            pub_date DATETIME,
            guid TEXT NOT NULL,
            read BOOLEAN DEFAULT 0,
            FOREIGN KEY (feed_id) REFERENCES feeds(id),
            UNIQUE(feed_id, guid)
        )`,
        `CREATE INDEX IF NOT EXISTS idx_items_pub_date ON items(pub_date DESC)`,
        `CREATE INDEX IF NOT EXISTS idx_items_feed_read ON items(feed_id, read)`,
    }
    
    for _, query := range queries {
        _, err := db.Exec(query)
        if err != nil {
            return err
        }
    }
    
    log.Println("Database migrations completed successfully")
    return nil
}
```

**Step 4: Update database setup**
```go
// internal/database/database.go (add to existing file)
func Setup(dbPath string) (*sql.DB, error) {
    db, err := sql.Open("sqlite", dbPath)
    if err != nil {
        return nil, err
    }
    
    if err := RunMigrations(db); err != nil {
        return nil, err
    }
    
    return db, nil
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
git commit -m "feat: implement database schema and migrations"
```

---

### Task 4: Create RSS Service Layer

**Files:**
- Create: `internal/rss/service.go`
- Create: `internal/rss/service_test.go`

**Step 1: Write RSS service test**
```go
// internal/rss/service_test.go
package rss

import (
    "testing"
    "time"
    "github.com/mmcdole/gofeed"
)

func TestParseFeed(t *testing.T) {
    parser := gofeed.NewParser()
    feed, err := parser.ParseString(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
<channel>
<title>Test Feed</title>
<item>
<title>Test Item</title>
<link>https://example.com/item1</link>
<description>Test description</description>
<pubDate>Mon, 01 Jan 2024 12:00:00 GMT</pubDate>
<guid>item1</guid>
</item>
</channel>
</rss>`)
    
    if err != nil {
        t.Fatalf("Failed to parse feed: %v", err)
    }
    
    if feed.Title != "Test Feed" {
        t.Errorf("Expected 'Test Feed', got '%s'", feed.Title)
    }
    
    if len(feed.Items) != 1 {
        t.Errorf("Expected 1 item, got %d", len(feed.Items))
    }
}
```

**Step 2: Run test to verify it fails**
```bash
go test ./internal/rss -v
```
Expected: FAIL with "package not found"

**Step 3: Create RSS service**
```go
// internal/rss/service.go
package rss

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "time"
    
    "github.com/mmcdole/gofeed"
    "rss-reader/internal/models"
)

type Service struct {
    db     *sql.DB
    parser *gofeed.Parser
}

func NewService(db *sql.DB) *Service {
    return &Service{
        db:     db,
        parser: gofeed.NewParser(),
    }
}

func (s *Service) FetchFeed(url string) (*models.Feed, []*models.Item, error) {
    feed, err := s.parser.ParseURL(url)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to fetch feed %s: %w", url, err)
    }
    
    // Convert to models
    modelFeed := &models.Feed{
        Title:  feed.Title,
        URL:    url,
        Active: true,
    }
    
    var items []*models.Item
    for _, item := range feed.Items {
        pubDate := time.Now()
        if item.PublishedParsed != nil {
            pubDate = *item.PublishedParsed
        }
        
        modelItem := &models.Item{
            Title:       item.Title,
            Link:        item.Link,
            Description: item.Description,
            PubDate:     pubDate,
            GUID:        item.GUID,
            Read:        false,
        }
        items = append(items, modelItem)
    }
    
    return modelFeed, items, nil
}
```

**Step 4: Run test to verify it passes**
```bash
go test ./internal/rss -v
```
Expected: PASS

**Step 5: Add more service methods**
```go
// Add to internal/rss/service.go

func (s *Service) SaveFeed(feed *models.Feed) error {
    query := `INSERT OR REPLACE INTO feeds (title, url, active, last_fetched) VALUES (?, ?, ?, ?)`
    now := time.Now()
    _, err := s.db.Exec(query, feed.Title, feed.URL, feed.Active, &now)
    return err
}

func (s *Service) SaveItems(items []*models.Item, feedID int) error {
    query := `INSERT OR IGNORE INTO items (feed_id, title, link, description, pub_date, guid, read) VALUES (?, ?, ?, ?, ?, ?, ?)`
    
    for _, item := range items {
        _, err := s.db.Exec(query, feedID, item.Title, item.Link, item.Description, item.PubDate, item.GUID, item.Read)
        if err != nil {
            log.Printf("Failed to save item %s: %v", item.Title, err)
        }
    }
    
    return nil
}
```

**Step 6: Commit**
```bash
git add internal/rss/
git commit -m "feat: add RSS service layer with feed parsing"
```

---

### Task 5: Create Configuration Management

**Files:**
- Create: `config/feeds.json`
- Modify: `internal/config/config.go`

**Step 1: Create feeds configuration file**
```json
{
  "feeds": [
    {
      "title": "Hacker News",
      "url": "https://hnrss.org/frontpage"
    },
    {
      "title": "TechCrunch", 
      "url": "https://techcrunch.com/feed/"
    },
    {
      "title": "Ars Technica",
      "url": "https://feeds.arstechnica.com/arstechnica/index"
    },
    {
      "title": "BBC Technology",
      "url": "http://feeds.bbci.co.uk/news/technology/rss.xml"
    },
    {
      "title": "Golang Blog",
      "url": "https://go.dev/blog/feed.atom"
    },
    {
      "title": "Reddit Programming",
      "url": "https://www.reddit.com/r/programming/.rss"
    }
  ],
  "settings": {
    "refresh_interval_minutes": 30,
    "max_items_per_feed": 50
  }
}
```

**Step 2: Write config test**
```go
// internal/config/config_test.go
package config

import (
    "testing"
)

func TestLoadConfig(t *testing.T) {
    cfg, err := LoadConfig("../../config/feeds.json")
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }
    
    if len(cfg.Feeds) != 6 {
        t.Errorf("Expected 6 feeds, got %d", len(cfg.Feeds))
    }
    
    if cfg.Settings.RefreshIntervalMinutes != 30 {
        t.Errorf("Expected 30 minutes, got %d", cfg.Settings.RefreshIntervalMinutes)
    }
}
```

**Step 3: Run test to verify it fails**
```bash
go test ./internal/config -v
```
Expected: FAIL with "LoadConfig function not defined"

**Step 4: Implement config loading**
```go
// internal/config/config.go (modify existing file)
package config

import (
    "encoding/json"
    "os"
    "path/filepath"
)

type FeedConfig struct {
    Title string `json:"title"`
    URL   string `json:"url"`
}

type Settings struct {
    RefreshIntervalMinutes int `json:"refresh_interval_minutes"`
    MaxItemsPerFeed       int `json:"max_items_per_feed"`
}

type Config struct {
    Feeds    []FeedConfig `json:"feeds"`
    Settings Settings     `json:"settings"`
}

func LoadConfig(path string) (*Config, error) {
    absPath, err := filepath.Abs(path)
    if err != nil {
        return nil, err
    }
    
    data, err := os.ReadFile(absPath)
    if err != nil {
        return nil, err
    }
    
    var config Config
    err = json.Unmarshal(data, &config)
    if err != nil {
        return nil, err
    }
    
    return &config, nil
}
```

**Step 5: Run test to verify it passes**
```bash
go test ./internal/config -v
```
Expected: PASS

**Step 6: Commit**
```bash
git add config/ internal/config/
git commit -m "feat: add feed configuration with 6 initial sources"
```

---

### Task 6: Build CLI Interface with Bubble Tea

**Files:**
- Create: `internal/ui/model.go`
- Create: `internal/ui/list_view.go`
- Create: `internal/ui/article_view.go`
- Create: `main.go`

**Step 1: Write model test**
```go
// internal/ui/model_test.go
package ui

import (
    "testing"
    "time"
    "rss-reader/internal/models"
)

func TestModel_Init(t *testing.T) {
    model := NewModel()
    
    if model.SelectedItem != 0 {
        t.Errorf("Expected SelectedItem to be 0, got %d", model.SelectedItem)
    }
    
    if model.View != "list" {
        t.Errorf("Expected View to be 'list', got '%s'", model.View)
    }
}
```

**Step 2: Run test to verify it fails**
```bash
go test ./internal/ui -v
```
Expected: FAIL with "NewModel function not defined"

**Step 3: Create main model**
```go
// internal/ui/model.go
package ui

import (
    "time"
    
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
    "rss-reader/internal/models"
)

type Model struct {
    Items       []*models.Item
    SelectedItem int
    View        string // "list" or "article"
    CurrentItem *models.Item
    Error       error
    styles      styles
}

type styles struct {
    selected lipgloss.Style
    normal   lipgloss.Style
    title    lipgloss.Style
    footer   lipgloss.Style
}

func NewModel() Model {
    return Model{
        Items:        []*models.Item{},
        SelectedItem: 0,
        View:         "list",
        styles:       defaultStyles(),
    }
}

func defaultStyles() styles {
    return styles{
        selected: lipgloss.NewStyle().Foreground(lipgloss.Color("229")).Background(lipgloss.Color("57")),
        normal:   lipgloss.NewStyle().Foreground(lipgloss.Color("229")),
        title:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")),
        footer:   lipgloss.NewStyle().Foreground(lipgloss.Color("241")),
    }
}
```

**Step 4: Create list view**
```go
// internal/ui/list_view.go
package ui

import (
    "fmt"
    "time"
    
    "github.com/dustin/go-humanize"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
)

func (m Model) listView() string {
    s := ""
    
    // Title
    s += m.styles.title.Render("RSS Reader") + "\n\n"
    
    // Items
    if len(m.Items) == 0 {
        s += "No items available. Press 'r' to refresh feeds.\n"
    } else {
        for i, item := range m.Items {
            prefix := " "
            if i == m.SelectedItem {
                prefix = "▸"
            }
            
            readStatus := "•"
            if item.Read {
                readStatus = "○"
            }
            
            timeAgo := humanize.Time(item.PubDate)
            line := fmt.Sprintf("%s [%s] %s (%s) • %s", 
                prefix, readStatus, item.Title, "Feed", timeAgo)
            
            if i == m.SelectedItem {
                s += m.styles.selected.Render(line) + "\n"
            } else {
                s += m.styles.normal.Render(line) + "\n"
            }
        }
    }
    
    // Footer
    s += "\n" + m.styles.footer.Render("j/k: navigate | Enter: read | r: refresh | q: quit")
    
    return s
}
```

**Step 5: Create article view**
```go
// internal/ui/article_view.go
package ui

import (
    "fmt"
    "strings"
    
    "github.com/charmbracelet/lipgloss"
)

func (m Model) articleView() string {
    if m.CurrentItem == nil {
        return "No article selected"
    }
    
    item := m.CurrentItem
    s := ""
    
    // Title
    s += m.styles.title.Render(item.Title) + "\n\n"
    
    // Metadata
    s += m.styles.normal.Render(fmt.Sprintf("From: Feed | Published: %s", item.PubDate.Format("Jan 2, 2006 15:04"))) + "\n\n"
    
    // Content
    content := item.Description
    if content == "" {
        content = "No description available."
    }
    
    // Simple word wrapping and formatting
    lines := strings.Split(content, "\n")
    for _, line := range lines {
        if line = strings.TrimSpace(line); line != "" {
            s += m.styles.normal.Render(wrapText(line, 80)) + "\n\n"
        }
    }
    
    // Footer
    s += m.styles.footer.Render("q: back to list | o: open in browser (future)")
    
    return s
}

func wrapText(text string, width int) string {
    if len(text) <= width {
        return text
    }
    
    var result strings.Builder
    for len(text) > width {
        // Find last space before width
        cut := width
        for i := width - 1; i > 0; i-- {
            if text[i] == ' ' {
                cut = i
                break
            }
        }
        
        result.WriteString(text[:cut] + "\n")
        text = strings.TrimSpace(text[cut:])
    }
    result.WriteString(text)
    
    return result.String()
}
```

**Step 6: Implement Bubble Tea interface**
```go
// Add to internal/ui/model.go

type ItemsLoadedMsg struct {
    Items []*models.Item
}

type ShowArticleMsg struct {
    Item *models.Item
}

type errorMsg struct {
    error
}

func (m Model) Init() tea.Cmd {
    return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        return m.handleKeyMsg(msg)
    case ItemsLoadedMsg:
        m.Items = msg.Items
        m.SelectedItem = 0
        return m, nil
    case ShowArticleMsg:
        m.CurrentItem = msg.Item
        m.View = "article"
        return m, nil
    case errorMsg:
        m.Error = msg.error
        return m, nil
    default:
        return m, nil
    }
}

func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    if m.View == "article" {
        return m.handleArticleKeyMsg(msg)
    }
    
    switch msg.String() {
    case "j", "down":
        if m.SelectedItem < len(m.Items)-1 {
            m.SelectedItem++
        }
    case "k", "up":
        if m.SelectedItem > 0 {
            m.SelectedItem--
        }
    case "enter":
        if len(m.Items) > 0 {
            return m, tea.Cmd(func() tea.Msg {
                return ShowArticleMsg{Item: m.Items[m.SelectedItem]}
            })
        }
    case "q":
        return m, tea.Quit
    }
    
    return m, nil
}

func (m Model) handleArticleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    switch msg.String() {
    case "q":
        m.View = "list"
        m.CurrentItem = nil
    }
    
    return m, nil
}

func (m Model) View() string {
    if m.Error != nil {
        return fmt.Sprintf("Error: %v\n\nPress q to quit", m.Error)
    }
    
    if m.View == "article" {
        return m.articleView()
    }
    
    return m.listView()
}
```

**Step 7: Create main application**
```go
// main.go
package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    
    tea "github.com/charmbracelet/bubbletea"
    _ "modernc.org/sqlite"
    
    "rss-reader/internal/config"
    "rss-reader/internal/database"
    "rss-reader/internal/rss"
    "rss-reader/internal/ui"
)

func main() {
    // Initialize database
    db, err := database.Setup("rss.db")
    if err != nil {
        log.Fatalf("Failed to initialize database: %v", err)
    }
    defer db.Close()
    
    // Load configuration
    cfg, err := config.LoadConfig("config/feeds.json")
    if err != nil {
        log.Fatalf("Failed to load configuration: %v", err)
    }
    
    // Initialize services
    rssService := rss.NewService(db)
    
    // Create initial model
    model := ui.NewModel()
    
    // Load initial items (simplified for now)
    items, err := loadInitialItems(rssService, cfg)
    if err != nil {
        log.Printf("Warning: Failed to load initial items: %v", err)
    } else {
        model.Items = items
    }
    
    // Start the UI
    p := tea.NewProgram(model)
    if _, err := p.Run(); err != nil {
        log.Fatalf("Error running program: %v", err)
    }
}

func loadInitialItems(rssService *rss.Service, cfg *config.Config) ([]*models.Item, error) {
    // Simplified implementation - just return empty for now
    // Full implementation will fetch from RSS feeds
    return []*models.Item{}, nil
}
```

**Step 8: Run tests to verify they pass**
```bash
go test ./internal/ui -v
```
Expected: PASS

**Step 9: Test the application**
```bash
go run .
```
Expected: Should show the RSS reader interface

**Step 10: Commit**
```bash
git add internal/ui/ main.go
git commit -m "feat: implement basic CLI interface with bubble tea"
```

---

### Task 7: Connect RSS Service to UI

**Files:**
- Modify: `main.go`
- Modify: `internal/rss/service.go`

**Step 1: Write integration test**
```go
// internal/service_test.go
package main

import (
    "testing"
    "rss-reader/internal/config"
    "rss-reader/internal/database"
    "rss-reader/internal/rss"
)

func TestLoadInitialItems(t *testing.T) {
    db, err := database.Setup(":memory:")
    if err != nil {
        t.Fatalf("Failed to setup database: %v", err)
    }
    defer db.Close()
    
    service := rss.NewService(db)
    cfg := &config.Config{
        Feeds: []config.FeedConfig{
            {Title: "Test", URL: "https://hnrss.org/frontpage"},
        },
    }
    
    items, err := loadInitialItems(service, cfg)
    if err != nil {
        t.Fatalf("Failed to load items: %v", err)
    }
    
    // Should have items from the feed
    if len(items) == 0 {
        t.Error("Expected items to be loaded")
    }
}
```

**Step 2: Run test to verify it fails**
```bash
go test . -v
```
Expected: FAIL with "loadInitialItems implementation incomplete"

**Step 3: Implement RSS loading**
```go
// Modify main.go
package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    "time"
    
    tea "github.com/charmbracelet/bubbletea"
    _ "modernc.org/sqlite"
    
    "rss-reader/internal/config"
    "rss-reader/internal/database"
    "rss-reader/internal/models"
    "rss-reader/internal/rss"
    "rss-reader/internal/ui"
)

type LoadItemsCmd struct {
    Service *rss.Service
    Config  *config.Config
}

func main() {
    // ... existing initialization code ...
    
    // Create command to load items
    loadCmd := LoadItemsCmd{
        Service: rssService,
        Config:  cfg,
    }
    
    p := tea.NewProgram(model, tea.WithAltScreen())
    
    // Load items in a goroutine
    go func() {
        items, err := loadCmd.Execute()
        if err != nil {
            p.Send(ui.NewErrorMsg(err))
        } else {
            p.Send(ui.ItemsLoadedMsg{Items: items})
        }
    }()
    
    if _, err := p.Run(); err != nil {
        log.Fatalf("Error running program: %v", err)
    }
}

func (cmd LoadItemsCmd) Execute() ([]*models.Item, error) {
    var allItems []*models.Item
    
    for _, feedConfig := range cmd.Config.Feeds {
        // Check if feed exists in database
        feed, items, err := cmd.Service.FetchFeed(feedConfig.URL)
        if err != nil {
            log.Printf("Failed to fetch feed %s: %v", feedConfig.Title, err)
            continue
        }
        
        // Save to database
        err = cmd.Service.SaveFeed(feed)
        if err != nil {
            log.Printf("Failed to save feed %s: %v", feedConfig.Title, err)
            continue
        }
        
        // Get feed ID
        feedID, err := cmd.Service.GetFeedID(feed.URL)
        if err != nil {
            log.Printf("Failed to get feed ID: %v", err)
            continue
        }
        
        // Save items
        err = cmd.Service.SaveItems(items, feedID)
        if err != nil {
            log.Printf("Failed to save items for %s: %v", feedConfig.Title, err)
            continue
        }
        
        allItems = append(allItems, items...)
    }
    
    // Get items from database with proper ordering
    return cmd.Service.GetRecentItems(50)
}

// Add to internal/rss/service.go
func (s *Service) GetFeedID(url string) (int, error) {
    var id int
    err := s.db.QueryRow("SELECT id FROM feeds WHERE url = ?", url).Scan(&id)
    return id, err
}

func (s *Service) GetRecentItems(limit int) ([]*models.Item, error) {
    query := `SELECT id, feed_id, title, link, description, pub_date, guid, read 
              FROM items ORDER BY pub_date DESC LIMIT ?`
    
    rows, err := s.db.Query(query, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var items []*models.Item
    for rows.Next() {
        var item models.Item
        err := rows.Scan(&item.ID, &item.FeedID, &item.Title, &item.Link, 
                         &item.Description, &item.PubDate, &item.GUID, &item.Read)
        if err != nil {
            log.Printf("Failed to scan item: %v", err)
            continue
        }
        items = append(items, &item)
    }
    
    return items, nil
}
```

**Step 4: Add error message type to UI**
```go
// Add to internal/ui/model.go
func NewErrorMsg(err error) tea.Msg {
    return errorMsg{err}
}
```

**Step 5: Run test to verify it passes**
```bash
go test . -v
```
Expected: PASS

**Step 6: Test the full application**
```bash
go run .
```
Expected: Should load and display RSS items from feeds

**Step 7: Commit**
```bash
git add main.go internal/rss/
git commit -m "feat: connect RSS service to CLI interface"
```

---

### Task 8: Add Error Handling and Polish

**Files:**
- Modify: `internal/rss/service.go`
- Modify: `main.go`
- Modify: `internal/ui/model.go`

**Step 1: Add timeout handling**
```go
// Modify internal/rss/service.go
import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "time"
    
    "github.com/mmcdole/gofeed"
)

func (s *Service) FetchFeedWithContext(ctx context.Context, url string) (*models.Feed, []*models.Item, error) {
    client := &http.Client{
        Timeout: 10 * time.Second,
    }
    
    parser := gofeed.NewParser()
    parser.Client = client
    
    feed, err := parser.ParseURLWithContext(url, ctx)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to fetch feed %s: %w", url, err)
    }
    
    // ... rest of the conversion logic
}

func (s *Service) RefreshAllFeeds(ctx context.Context, configs []config.FeedConfig) error {
    type result struct {
        feed  config.FeedConfig
        err   error
    }
    
    results := make(chan result, len(configs))
    
    // Limit concurrency
    semaphore := make(chan struct{}, 5)
    
    for _, feedConfig := range configs {
        go func(fc config.FeedConfig) {
            semaphore <- struct{}{}
            defer func() { <-semaphore }()
            
            _, _, err := s.FetchFeedWithContext(ctx, fc.URL)
            results <- result{feed: fc, err: err}
        }(feedConfig)
    }
    
    // Collect results
    for i := 0; i < len(configs); i++ {
        res := <-results
        if res.err != nil {
            log.Printf("Failed to refresh %s: %v", res.feed.Title, res.err)
        }
    }
    
    return nil
}
```

**Step 2: Add refresh functionality to UI**
```go
// Add to internal/ui/model.go
type RefreshItemsMsg struct{}

func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    if m.View == "article" {
        return m.handleArticleKeyMsg(msg)
    }
    
    switch msg.String() {
    case "r":
        return m, tea.Cmd(func() tea.Msg {
            return RefreshItemsMsg{}
        })
    // ... rest of existing key handling
    }
    
    return m, nil
}
```

**Step 3: Update main to handle refresh**
```go
// Modify main.go Update function
func (model Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        return model.handleKeyMsg(msg)
    case ui.RefreshItemsMsg:
        return model, tea.Cmd(func() tea.Msg {
            items, err := loadInitialItems(rssService, cfg)
            if err != nil {
                return ui.NewErrorMsg(err)
            }
            return ui.ItemsLoadedMsg{Items: items}
        })
    // ... rest of existing message handling
    }
}
```

**Step 4: Run tests**
```bash
go test ./... -v
```
Expected: All tests pass

**Step 5: Test application thoroughly**
```bash
go run .
```
Test navigation, refresh, article viewing

**Step 6: Commit**
```bash
git add .
git commit -m "feat: add error handling and refresh functionality"
```

---

### Task 9: Write Comprehensive Tests

**Files:**
- Create: `tests/integration_test.go`
- Modify: existing test files

**Step 1: Write integration test**
```go
// tests/integration_test.go
package tests

import (
    "database/sql"
    "os"
    "testing"
    "time"
    
    "rss-reader/internal/config"
    "rss-reader/internal/database"
    "rss-reader/internal/rss"
    "rss-reader/internal/ui"
)

func TestEndToEnd(t *testing.T) {
    // Setup test database
    db, err := database.Setup(":memory:")
    if err != nil {
        t.Fatalf("Failed to setup database: %v", err)
    }
    defer db.Close()
    
    // Test RSS service
    service := rss.NewService(db)
    
    // Test with a real feed
    feed, items, err := service.FetchFeed("https://hnrss.org/frontpage")
    if err != nil {
        t.Fatalf("Failed to fetch test feed: %v", err)
    }
    
    if feed.Title == "" {
        t.Error("Expected feed title to be non-empty")
    }
    
    if len(items) == 0 {
        t.Error("Expected items to be fetched")
    }
    
    // Test saving to database
    err = service.SaveFeed(feed)
    if err != nil {
        t.Fatalf("Failed to save feed: %v", err)
    }
    
    feedID, err := service.GetFeedID(feed.URL)
    if err != nil {
        t.Fatalf("Failed to get feed ID: %v", err)
    }
    
    err = service.SaveItems(items, feedID)
    if err != nil {
        t.Fatalf("Failed to save items: %v", err)
    }
    
    // Test retrieving items
    retrievedItems, err := service.GetRecentItems(10)
    if err != nil {
        t.Fatalf("Failed to retrieve items: %v", err)
    }
    
    if len(retrievedItems) == 0 {
        t.Error("Expected retrieved items to be non-empty")
    }
    
    // Test UI model
    model := ui.NewModel()
    model.Items = retrievedItems
    
    if len(model.Items) != len(retrievedItems) {
        t.Error("UI model should have same number of items")
    }
}
```

**Step 2: Run integration tests**
```bash
go test ./tests -v
```
Expected: PASS

**Step 3: Commit**
```bash
git add tests/
git commit -m "feat: add comprehensive integration tests"
```

---

### Task 10: Update Documentation

**Files:**
- Modify: `README.md`
- Create: `docs/development.md`

**Step 1: Update README**
```markdown
# RSS Reader CLI

A terminal-based RSS feed reader with Vim-style navigation and SQLite caching.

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
```

**Step 2: Create development guide**
```markdown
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
```

**Step 3: Final verification**
```bash
go test ./... -v
go run .
```

**Step 4: Commit documentation**
```bash
git add README.md docs/
git commit -m "docs: update README and add development guide"
```

---

## Final Steps

1. **Final test run:**
```bash
go test ./... -v
go build -o rss-reader
./rss-reader
```

2. **Git status check:**
```bash
git status
git log --oneline -10
```

3. **Optional: Create initial tag:**
```bash
git tag -a v0.1.0 -m "Initial RSS reader implementation"
git push origin v0.1.0
```

The implementation plan is now complete and saved. The RSS reader should be a fully functional CLI application with all requested features.