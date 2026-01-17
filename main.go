package main

import (
	"log"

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
	db, err := database.Setup("rss.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	cfg, err := config.LoadConfig("config/feeds.json")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	rssService := rss.NewService(db)

	model := ui.NewModel(rssService)

	loadCmd := LoadItemsCmd{
		Service: rssService,
		Config:  cfg,
	}

	p := tea.NewProgram(model)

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
		feed, items, err := cmd.Service.FetchFeed(feedConfig.URL)
		if err != nil {
			log.Printf("Failed to fetch feed %s: %v", feedConfig.Title, err)
			continue
		}

		err = cmd.Service.SaveFeed(feed)
		if err != nil {
			log.Printf("Failed to save feed %s: %v", feedConfig.Title, err)
			continue
		}

		feedID, err := cmd.Service.GetFeedID(feed.URL)
		if err != nil {
			log.Printf("Failed to get feed ID: %v", err)
			continue
		}

		err = cmd.Service.SaveItems(items, feedID)
		if err != nil {
			log.Printf("Failed to save items for %s: %v", feedConfig.Title, err)
			continue
		}

		allItems = append(allItems, items...)
	}

	return cmd.Service.GetRecentItems(50)
}

func loadInitialItems(rssService *rss.Service, cfg *config.Config) ([]*models.Item, error) {
	cmd := LoadItemsCmd{
		Service: rssService,
		Config:  cfg,
	}
	return cmd.Execute()
}
