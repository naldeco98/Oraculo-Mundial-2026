package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// RSS definitions for Google News parsing
type RSS struct {
	XMLName xml.Name `xml:"rss"`
	Channel Channel  `xml:"channel"`
}

type Channel struct {
	Title string `xml:"title"`
	Items []Item `xml:"item"`
}

type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

// TeamNews holds the parsed sentiment and headlines for a team
type TeamNews struct {
	TeamName    string    `json:"team_name"`
	Sentiment   float64   `json:"sentiment"` // -1.0 to 1.0
	Headlines   []string  `json:"headlines"`
	LastUpdated time.Time `json:"last_updated"`
}

// Thread-safe cache for team news
type TeamNewsCache struct {
	sync.RWMutex
	Cache map[string]*TeamNews
}

var newsCache = &TeamNewsCache{
	Cache: make(map[string]*TeamNews),
}

// Keyword lists for sentiment parsing
var positiveKeywords = []string{
	"fit", "returns", "return", "boost", "available", "recovered", "ready",
	"healed", "strength", "stars", "win", "victory", "motivated", "optimistic",
	"available again", "passed fit", "key boost", "training again", "heals",
}

var negativeKeywords = []string{
	"injury", "injured", "out", "miss", "misses", "missing", "doubtful",
	"suspended", "suspension", "ruled out", "crisis", "blow", "sprain",
	"fracture", "doubt", "concussion", "tear", "limp", "stretchered", "calf",
	"hamstring", "knee", "ankle", "blow", "sidelined", "defeat", "loss",
}

// FetchAndCacheTeamNews fetches news from Google News RSS and calculates sentiment
func FetchAndCacheTeamNews(teamName string) (*TeamNews, error) {
	// Check cache first (limit live fetch rate)
	newsCache.RLock()
	cached, exists := cachedNewsValid(teamName)
	newsCache.RUnlock()

	if exists {
		return cached, nil
	}

	// Fetch live RSS
	query := fmt.Sprintf("%s national football team", teamName)
	rssURL := fmt.Sprintf("https://news.google.com/rss/search?q=%s&hl=en-US&gl=US&ceid=US:en", url.QueryEscape(query))

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(rssURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch RSS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("RSS endpoint returned status %s", resp.Status)
	}

	var rss RSS
	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		return nil, fmt.Errorf("failed to parse RSS XML: %w", err)
	}

	// Analyze headlines
	posCount := 0
	negCount := 0
	var headlines []string

	// Check up to the first 10 items
	for i, item := range rss.Channel.Items {
		if i >= 10 {
			break
		}

		titleLower := strings.ToLower(item.Title)
		descLower := strings.ToLower(item.Description)

		// Keyword counting
		for _, kw := range positiveKeywords {
			if strings.Contains(titleLower, kw) || strings.Contains(descLower, kw) {
				posCount++
			}
		}
		for _, kw := range negativeKeywords {
			if strings.Contains(titleLower, kw) || strings.Contains(descLower, kw) {
				negCount++
			}
		}

		// Keep top 3 clean headlines
		if len(headlines) < 3 {
			// Google news titles often end with " - Source Name"
			cleanTitle := item.Title
			if idx := strings.LastIndex(cleanTitle, " - "); idx != -1 {
				cleanTitle = cleanTitle[:idx]
			}
			headlines = append(headlines, cleanTitle)
		}
	}

	// Sentiment Calculation (Laplace-smoothed Bayesian prior)
	// Ranges from -1.0 to 1.0. Defaults to 0.0 if no keywords found.
	sentiment := 0.0
	totalHits := posCount + negCount
	if totalHits > 0 {
		sentiment = float64(posCount-negCount) / float64(totalHits+1)
	}

	tn := &TeamNews{
		TeamName:    teamName,
		Sentiment:   sentiment,
		Headlines:   headlines,
		LastUpdated: time.Now(),
	}

	// Save to cache
	newsCache.Lock()
	newsCache.Cache[teamName] = tn
	newsCache.Unlock()

	return tn, nil
}

// GetCachedNews retrieves news from cache, returns 0 sentiment if missing
func GetCachedNews(teamName string) *TeamNews {
	newsCache.RLock()
	defer newsCache.RUnlock()

	if tn, ok := newsCache.Cache[teamName]; ok {
		return tn
	}

	// Return neutral fallback if cache miss
	return &TeamNews{
		TeamName:    teamName,
		Sentiment:   0.0,
		Headlines:   []string{"No hay noticias recientes registradas."},
		LastUpdated: time.Now(),
	}
}

// Helper to check if cache is valid (< 15 minutes old)
func cachedNewsValid(teamName string) (*TeamNews, bool) {
	tn, ok := newsCache.Cache[teamName]
	if !ok {
		return nil, false
	}
	// Valid for 15 minutes
	if time.Since(tn.LastUpdated) > 15*time.Minute {
		return nil, false
	}
	return tn, true
}

// StartNewsBackgroundUpdater runs a background cron to update all teams sequentially
func StartNewsBackgroundUpdater(teamsProvider func() []Team) {
	go func() {
		for {
			teams := teamsProvider()
			if len(teams) > 0 {
				log.Println("Background worker: Updating team news and sentiment...")
				for _, t := range teams {
					_, err := FetchAndCacheTeamNews(t.NameEn)
					if err != nil {
						// Log and continue, don't crash the background loop
						log.Printf("Background worker error fetching news for %s: %v", t.NameEn, err)
					}
					// Sleep 250ms between teams to prevent hitting Google rate limits
					time.Sleep(250 * time.Millisecond)
				}
				log.Println("Background worker: Team news update complete.")
			}
			// Refresh every 20 minutes
			time.Sleep(20 * time.Minute)
		}
	}()
}
