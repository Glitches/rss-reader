package rss

import (
	"encoding/xml"
	"os"
	"path/filepath"
)

type OPML struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    OPMLHead `xml:"head"`
	Body    OPMLBody `xml:"body"`
}

type OPMLHead struct {
	Title string `xml:"title"`
}

type OPMLBody struct {
	Outlines []OPMLOutline `xml:"outline"`
}

type OPMLOutline struct {
	XMLName  xml.Name      `xml:"outline"`
	Text     string        `xml:"text,attr,omitempty"`
	Title    string        `xml:"title,attr,omitempty"`
	Type     string        `xml:"type,attr,omitempty"`
	XMLURL   string        `xml:"xmlUrl,attr,omitempty"`
	HTMLURL  string        `xml:"htmlUrl,attr,omitempty"`
	Outlines []OPMLOutline `xml:"outline"`
}

type FeedOutline struct {
	Title string
	URL   string
}

func ImportOPML(path string) ([]FeedOutline, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var opml OPML
	err = xml.Unmarshal(data, &opml)
	if err != nil {
		return nil, err
	}

	var feeds []FeedOutline
	extractFeeds(opml.Body.Outlines, &feeds)

	return feeds, nil
}

func extractFeeds(outlines []OPMLOutline, feeds *[]FeedOutline) {
	for _, outline := range outlines {
		if outline.Type == "rss" || outline.Type == "atom" || outline.XMLURL != "" {
			if outline.XMLURL != "" {
				title := outline.Title
				if title == "" {
					title = outline.Text
				}
				*feeds = append(*feeds, FeedOutline{
					Title: title,
					URL:   outline.XMLURL,
				})
			}
		}
		if len(outline.Outlines) > 0 {
			extractFeeds(outline.Outlines, feeds)
		}
	}
}

func ExportOPML(path string, feeds []struct {
	title string
	url   string
}) error {
	opml := OPML{
		Version: "1.0",
		Head: OPMLHead{
			Title: "RSS Reader Feeds",
		},
		Body: OPMLBody{
			Outlines: make([]OPMLOutline, len(feeds)),
		},
	}

	for i, feed := range feeds {
		opml.Body.Outlines[i] = OPMLOutline{
			Text:   feed.title,
			Title:  feed.title,
			Type:   "rss",
			XMLURL: feed.url,
		}
	}

	data, err := xml.MarshalIndent(opml, "", "    ")
	if err != nil {
		return err
	}

	header := []byte(`<?xml version="1.0" encoding="UTF-8"?>
`)
	fullContent := append(header, data...)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	return os.WriteFile(path, fullContent, 0644)
}
