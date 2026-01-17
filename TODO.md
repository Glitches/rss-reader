# RSS Reader - Improvement Tasks

This document outlines planned improvements and new functionalities for the RSS Reader project.

## High Priority

| ID | Task | Priority | Status |
|----|------|----------|--------|
| 1 | OPML Import/Export support for feed list migration | high | **completed** |
| 2 | Search functionality across all articles | high | **completed** |
| 3 | In-app Feed Management (add/remove/enable/disable feeds) | high | pending |

## Medium Priority

| ID | Task | Priority | Status |
|----|------|----------|--------|
| 4 | Favorites/Bookmarks for starring articles | medium | pending |
| 5 | Keyboard Shortcuts Help Screen | medium | pending |
| 6 | Progress Indicators for feed refresh | medium | pending |
| 7 | Per-feed Refresh Intervals configuration | medium | pending |

## Low Priority

| ID | Task | Priority | Status |
|----|------|----------|--------|
| 8 | Categories/Folders for feed organization | low | pending |
| 9 | Article Filtering by Feed selection | low | pending |
| 10 | Image Preview in article list | low | pending |
| 11 | Error Recovery UI for failed feed refreshes | low | pending |
| 12 | Customizable Keybindings configuration | low | pending |
| 13 | Dark/Light Theme Toggle | low | pending |
| 14 | Content Full-text Search with SQLite FTS | low | pending |
| 15 | Better Error Handling with retries and backoff | low | pending |
| 16 | Config Validation for feed URLs | low | pending |
| 17 | Concurrent Feed Fetching improvements | low | pending |

## Task Details

### 1. OPML Import/Export
- Import feeds from OPML files (standard RSS reader format)
- Export current feeds to OPML for migration to other readers
- Add menu option or command: `i` (import), `e` (export)

### 2. Search Functionality
- Search across all article titles and descriptions
- Press `/` to open search input
- `n` / `N` for next/previous match
- Highlight search results in list view

### 3. In-app Feed Management
- Add feeds via URL input
- Remove feeds with confirmation
- Enable/disable feeds without removing
- Show feed list view: press `f`

### 4. Favorites/Bookmarks
- Star articles with `s` key
- View only starred items (filter mode)
- Persist favorites in database

### 5. Keyboard Shortcuts Help Screen
- Press `?` to show help overlay
- List all available keybindings
- Group by context (list view, article view, etc.)

### 6. Progress Indicators
- Show refresh progress bar
- Display "Fetching feed X of Y" during refresh
- Show success/failure status per feed

### 7. Per-feed Refresh Intervals
- Allow different refresh rates per feed
- High-frequency feeds: 15 min, Low-frequency: hours
- Store interval in database or config

### 8. Categories/Folders
- Organize feeds into named groups
- Filter by category in UI
- Edit categories in feed management view

### 9. Article Filtering by Feed
- Press `f` to show feeds list
- Select feed to view only its items
- Show current filter indicator in footer

### 10. Image Preview
- Extract images from feed entries
- Show thumbnails in article list
- Optional: toggle via settings

### 11. Error Recovery UI
- Show failed feeds in UI
- Allow retry individual feeds
- Display error messages clearly

### 12. Customizable Keybindings
- Define keybindings in config file
- Support vi-mode and emacs-style bindings
- UI to view current bindings

### 13. Dark/Light Theme Toggle
- Add explicit theme toggle command
- Save preference in config
- Support terminal theme detection

### 14. Content Full-text Search
- Enable SQLite FTS5 extension
- Index article content for fast searching
- Search within descriptions and content

### 15. Better Error Handling
- Retry failed feeds with exponential backoff
- Circuit breaker for persistently failing feeds
- Network error differentiation

### 16. Config Validation
- Validate URL format before adding feed
- Test connectivity before accepting feed
- Detect duplicate feeds

### 17. Concurrent Fetching Improvements
- Adjustable concurrency limits
- Priority-based fetching
- Background refresh with minimal UI impact
