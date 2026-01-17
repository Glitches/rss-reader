package ui

import (
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
	"rss-reader/internal/models"
)

func TestModel_Init(t *testing.T) {
	model := NewModel(nil)

	if model.SelectedItem != 0 {
		t.Errorf("Expected SelectedItem to be 0, got %d", model.SelectedItem)
	}

	if model.currentView != "list" {
		t.Errorf("Expected currentView to be 'list', got '%s'", model.currentView)
	}
}

func TestModel_Update_QuitFromArticle(t *testing.T) {
	model := NewModel(nil)
	model.currentView = "article"
	model.CurrentItem = &models.Item{
		Title: "Test Article",
		Link:  "https://example.com",
	}

	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}
	newModel, _ := model.Update(keyMsg)

	updatedModel := newModel.(Model)
	if updatedModel.currentView != "list" {
		t.Errorf("Expected currentView to be 'list', got '%s'", updatedModel.currentView)
	}

	if updatedModel.CurrentItem != nil {
		t.Error("Expected CurrentItem to be nil after quit")
	}
}

func TestModel_Update_OpenBrowser(t *testing.T) {
	model := NewModel(nil)
	model.currentView = "article"
	model.CurrentItem = &models.Item{
		Title: "Test Article",
		Link:  "https://example.com/article",
	}

	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")}
	_, cmd := model.Update(keyMsg)

	if cmd == nil {
		t.Error("Expected non-nil command for opening browser")
	}
}

func TestModel_Update_OpenNoLink(t *testing.T) {
	model := NewModel(nil)
	model.currentView = "article"
	model.CurrentItem = &models.Item{
		Title: "Test Article",
		Link:  "",
	}

	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")}
	_, cmd := model.Update(keyMsg)

	if cmd != nil {
		t.Error("Expected nil command when no link available")
	}
}

func TestModel_Update_ListViewNavigation(t *testing.T) {
	model := NewModel(nil)
	model.Items = []*models.Item{
		{Title: "Item 1", PubDate: time.Now()},
		{Title: "Item 2", PubDate: time.Now()},
	}

	downMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}
	newModel, _ := model.Update(downMsg)

	updatedModel := newModel.(Model)
	if updatedModel.SelectedItem != 1 {
		t.Errorf("Expected SelectedItem to be 1, got %d", updatedModel.SelectedItem)
	}

	upMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}
	newModel2, _ := newModel.Update(upMsg)

	updatedModel2 := newModel2.(Model)
	if updatedModel2.SelectedItem != 0 {
		t.Errorf("Expected SelectedItem to be 0, got %d", updatedModel2.SelectedItem)
	}
}

func TestModel_Update_EnterShowsArticle(t *testing.T) {
	model := NewModel(nil)
	model.Items = []*models.Item{
		{Title: "Test Item", Link: "https://example.com", PubDate: time.Now()},
	}

	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	_, cmd := model.Update(enterMsg)

	if cmd == nil {
		t.Error("Expected non-nil command for showing article")
	}
}
