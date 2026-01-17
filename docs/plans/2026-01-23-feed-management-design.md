# In-app Feed Management Design

## Overview

Implement comprehensive feed management functionality allowing users to add, remove, enable, and disable RSS feeds from within the application interface.

## Requirements

From TODO.md Task 3:
- Add feeds via URL input
- Remove feeds with confirmation  
- Enable/disable feeds without removing
- Show feed list view: press `f`

### Design Decisions

- **Feed Addition**: Validate URL format and test connectivity before adding
- **Article Retention**: Keep articles from removed feeds for 30 days, then auto-delete
- **Feed List Display**: Detailed list showing name, status, last fetch time, and article count
- **Architecture**: Dedicated feed view integrated into existing Bubble Tea model

## Architecture

### New Component Structure

**FeedList Component** (`feeds_view.go`):
- Lists all feeds with details (name, status, last fetch, article count)
- Keyboard navigation (j/k/up/down)
- Action keys: 'a'=add, 'd'=delete, 'space'=toggle, 'enter'=edit

**Enhanced Input System**:
- Reuses existing inputMode infrastructure
- New inputAction types: "add-feed", "edit-feed", "confirm-delete"
- URL validation and connectivity testing
- Feed preview before adding

### Model Extensions

```go
type Model struct {
    // Existing fields...
    feeds         []*models.Feed
    selectedFeed  int
    feedEditMode  string
}
```

### Message Types

```go
type FeedListLoadedMsg struct{ Feeds []*models.Feed }
type AddFeedMsg struct{ URL string; Error error }
type RemoveFeedMsg struct{ FeedID int; Error error }
type ToggleFeedMsg struct{ FeedID int; Error error }
type FeedTestMsg struct{ URL string; Title string; SampleItems []string; Error error }
```

## Database Schema

### Feeds Table Enhancement
```sql
ALTER TABLE feeds ADD COLUMN article_count INTEGER DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_feeds_active ON feeds(active);
```

### Article Retention Enhancement  
```sql
ALTER TABLE items ADD COLUMN removed_feed_id INTEGER;
ALTER TABLE items ADD COLUMN removed_at DATETIME;
CREATE INDEX IF NOT EXISTS idx_items_removed_feed ON items(removed_feed_id);
```

## Service Layer

### New RSS Service Methods
- `AddFeed(url, name) error` - validates and adds feed
- `RemoveFeed(id, keepArticles bool) error` - handles removal with article retention
- `ToggleFeedStatus(id) error` - enables/disables feed  
- `GetFeedsWithStats() ([]FeedWithStats, error)` - for display
- `TestFeedURL(url) (title, sampleItems, error)` - validation

### Database Methods
- `AddFeed(url, name string) error`
- `RemoveFeed(id int, keepArticles bool) error`
- `ToggleFeedStatus(id int) error`
- `GetFeedsWithStats() ([]FeedWithStats, error)`
- `MarkFeedArticlesAsRemoved(feedID int) error`
- `CleanupOldRemovedArticles(olderThan time.Duration) error`

## User Interface

### Navigation
- List view: press 'f' → feed management view
- Feed view: press 'q' → back to list view

### Feed View Keybindings
- `j/k` or `up/down`: Navigate feeds
- `a`: Add new feed
- `d`: Remove selected feed  
- `space`: Toggle enable/disable
- `enter`: Edit feed details
- `q`: Back to article list

### Input Modes
- **Add Feed**: URL input with validation and preview
- **Confirm Delete**: Yes/No confirmation
- **Edit Feed**: Modify feed URL or name

## Error Handling

### Network/Validation Errors
- Invalid URLs: "Invalid URL format"
- Connectivity: "Could not reach feed" with retry
- Parse errors: "Feed format not supported"
- Duplicate feeds: "Feed already exists"

### User Experience
- Errors show as temporary overlays (5 seconds)
- Non-critical errors don't interrupt workflow
- Success operations show brief confirmations
- Article cleanup runs in background

## Implementation Plan

### Phase 1: Database & Service Layer
1. Create database migration
2. Implement FeedService methods
3. Add database operations
4. Write unit tests

### Phase 2: UI Components  
1. Create feeds_view.go component
2. Add feed view to Model
3. Implement message handling
4. Add keyboard navigation

### Phase 3: Integration & Testing
1. Connect UI to service layer
2. Implement error handling
3. Add integration tests
4. Manual testing and polish

## Testing Strategy

### Unit Tests
- Database operations with test database
- FeedService methods with mocked HTTP
- UI component behavior

### Integration Tests  
- Full feed addition workflow
- Article retention cleanup
- Error scenarios

### Performance Tests
- Large feed list handling
- Background cleanup performance
- Database query optimization