package ui

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"rss-reader/internal/models"
	"rss-reader/internal/rss"
)

type Model struct {
	Items         []*models.Item
	SelectedItem  int
	currentView   string
	CurrentItem   *models.Item
	Error         error
	styles        styles
	service       *rss.Service
	inputMode     bool
	inputValue    string
	inputPrompt   string
	inputAction   string
	searchQuery   string
	searchResults []*models.Item
	searchMode    bool
	originalItems []*models.Item
	filterMode    string
	filterValue   int
	onlyUnread    bool
	viewport      viewport.Model
}

type styles struct {
	selected lipgloss.Style
	normal   lipgloss.Style
	title    lipgloss.Style
	footer   lipgloss.Style
}

func NewModel(service *rss.Service) Model {
	vp := viewport.New(0, 0)
	return Model{
		Items:        []*models.Item{},
		SelectedItem: 0,
		currentView:  "list",
		styles:       defaultStyles(),
		service:      service,
		viewport:     vp,
	}
}

func defaultStyles() styles {
	return styles{
		selected: lipgloss.NewStyle().Foreground(lipgloss.Color("#1a1b26")).Background(lipgloss.Color("#7aa2f7")),
		normal:   lipgloss.NewStyle().Foreground(lipgloss.Color("#c0caf5")),
		title:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7aa2f7")),
		footer:   lipgloss.NewStyle().Foreground(lipgloss.Color("#565f89")),
	}
}

type ItemsLoadedMsg struct {
	Items []*models.Item
}

type ShowArticleMsg struct {
	Item *models.Item
}

type RefreshItemsMsg struct{}

type errorMsg struct {
	error
}

type ReloadItemsMsg struct{}

type OPMLImportMsg struct {
	Path  string
	Count int
	Error error
}

type OPMLExportMsg struct {
	Path  string
	Error error
}

type SearchMsg struct {
	Query string
	Items []*models.Item
	Error error
}

type ClearSearchMsg struct{}

type InputMsg struct {
	Value  string
	Prompt string
	Action string
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)
	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width
		m.viewport.Height = msg.Height - 3 // Leave space for header and footer
		return m, nil
	case ItemsLoadedMsg:
		m.Items = msg.Items
		m.SelectedItem = 0
		return m, nil
	case ShowArticleMsg:
		m.CurrentItem = msg.Item
		m.currentView = "article"
		if m.service != nil {
			m.service.MarkItemAsRead(msg.Item.ID)
		}
		return m, func() tea.Msg {
			return ReloadItemsMsg{}
		}
	case RefreshItemsMsg:
		return m, func() tea.Msg {
			return ReloadItemsMsg{}
		}
	case ReloadItemsMsg:
		if m.service != nil {
			items, err := m.service.GetRecentItems(50)
			if err == nil {
				m.Items = items
				if m.CurrentItem != nil {
					for i, item := range m.Items {
						if item.ID == m.CurrentItem.ID {
							m.SelectedItem = i
							break
						}
					}
				}
			}
		}
		return m, nil
	case errorMsg:
		m.Error = msg.error
		return m, nil
	case OPMLImportMsg:
		if msg.Error != nil {
			m.Error = msg.Error
		}
		return m, func() tea.Msg {
			return ReloadItemsMsg{}
		}
	case OPMLExportMsg:
		if msg.Error != nil {
			m.Error = msg.Error
		}
		return m, nil
	case SearchMsg:
		if msg.Error != nil {
			m.Error = msg.Error
		} else {
			m.searchResults = msg.Items
			m.Items = msg.Items
			m.SelectedItem = 0
			m.searchMode = true
		}
		return m, nil
	case ClearSearchMsg:
		m.searchMode = false
		m.searchQuery = ""
		m.searchResults = nil
		m.Items = m.originalItems
		m.SelectedItem = 0
		return m, nil
	default:
		return m, nil
	}
}

func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.currentView == "article" {
		return m.handleArticleKeyMsg(msg)
	}

	if m.inputMode {
		return m.handleInputKeyMsg(msg)
	}

	switch msg.String() {
	case "j", "down":
		if m.SelectedItem < len(m.Items)-1 {
			m.SelectedItem++
			m.scrollToSelected()
		}
	case "k", "up":
		if m.SelectedItem > 0 {
			m.SelectedItem--
			m.scrollToSelected()
		}
	case "r":
		return m, tea.Cmd(func() tea.Msg {
			return RefreshItemsMsg{}
		})
	case "enter":
		if len(m.Items) > 0 {
			return m, tea.Cmd(func() tea.Msg {
				return ShowArticleMsg{Item: m.Items[m.SelectedItem]}
			})
		}
	case "i":
		m.inputMode = true
		m.inputValue = ""
		m.inputPrompt = "Import OPML file path: "
		m.inputAction = "import"
		return m, nil
	case "e":
		m.inputMode = true
		m.inputValue = ""
		m.inputPrompt = "Export OPML file path: "
		m.inputAction = "export"
		return m, nil
	case "/":
		m.inputMode = true
		m.inputValue = ""
		m.inputPrompt = "Search: "
		m.inputAction = "search"
		return m, nil
	case "n":
		if m.searchMode && m.SelectedItem < len(m.Items)-1 {
			m.SelectedItem++
		}
	case "N":
		if m.searchMode && m.SelectedItem > 0 {
			m.SelectedItem--
		}
	case "esc":
		if m.searchMode {
			m.searchMode = false
			m.searchQuery = ""
			m.searchResults = nil
			m.Items = m.originalItems
			m.SelectedItem = 0
		}
	case "q":
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) handleInputKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.inputValue == "" {
			m.inputMode = false
			return m, nil
		}
		if m.inputAction == "import" {
			m.inputMode = false
			return m, func() tea.Msg {
				count, err := m.service.ImportOPMLFeeds(m.inputValue)
				return OPMLImportMsg{Path: m.inputValue, Count: count, Error: err}
			}
		}
		if m.inputAction == "export" {
			m.inputMode = false
			return m, func() tea.Msg {
				err := m.service.ExportOPML(m.inputValue)
				return OPMLExportMsg{Path: m.inputValue, Error: err}
			}
		}
		if m.inputAction == "search" {
			m.inputMode = false
			m.originalItems = m.Items
			m.searchQuery = m.inputValue
			return m, func() tea.Msg {
				items, err := m.service.SearchItems(m.inputValue, 50)
				return SearchMsg{Query: m.inputValue, Items: items, Error: err}
			}
		}
	case "esc":
		m.inputMode = false
		m.inputValue = ""
		return m, nil
	case "backspace":
		if len(m.inputValue) > 0 {
			m.inputValue = m.inputValue[:len(m.inputValue)-1]
		}
	default:
		if len(msg.String()) == 1 {
			m.inputValue += msg.String()
		}
	}
	return m, nil
}

func (m Model) handleArticleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		m.currentView = "list"
		m.CurrentItem = nil
	case "o":
		if m.CurrentItem != nil && m.CurrentItem.Link != "" {
			return m, openBrowserCmd(m.CurrentItem.Link)
		}
	}

	return m, nil
}

func openBrowserCmd(url string) tea.Cmd {
	return func() tea.Msg {
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", url)
		case "linux":
			cmd = exec.Command("xdg-open", url)
		case "windows":
			cmd = exec.Command("cmd", "/c", "start", url)
		default:
			return nil
		}
		cmd.Start()
		return nil
	}
}

func (m Model) View() string {
	if m.Error != nil {
		return fmt.Sprintf("Error: %v\n\nPress q to quit", m.Error)
	}

	if m.currentView == "article" {
		return m.articleView()
	}

	if m.inputMode {
		return m.inputView()
	}

	return m.listView()
}

func (m Model) inputView() string {
	return m.styles.normal.Render(m.inputPrompt + m.inputValue + "\n\nPress Enter to confirm, Esc to cancel")
}

func NewErrorMsg(err error) tea.Msg {
	return errorMsg{err}
}
