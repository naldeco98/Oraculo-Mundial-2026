package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Embed fallback data files
//go:embed data/teams_fallback.json
var embeddedTeamsJSON []byte

//go:embed data/games_fallback.json
var embeddedGamesJSON []byte

const (
	teamsAPIURL    = "https://worldcup26.ir/get/teams"
	gamesAPIURL    = "https://worldcup26.ir/get/games"
	teamsGitHubURL = "https://raw.githubusercontent.com/rezarahiminia/worldcup2026/main/football.teams.json"
	gamesGitHubURL = "https://raw.githubusercontent.com/rezarahiminia/worldcup2026/main/football.matches.json"
)

// FetchTeamsResponse is the JSON wrapper for the teams endpoint
type FetchTeamsResponse struct {
	Teams []Team `json:"teams"`
}

// FetchGamesResponse is the JSON wrapper for the games endpoint
type FetchGamesResponse struct {
	Games []Match `json:"games"`
}

// parseTeams tries to decode team data from either wrapped or flat JSON array formats
func parseTeams(rawData []byte) ([]Team, error) {
	// Try parsing as the API's wrapped response first
	var wrapped FetchTeamsResponse
	if err := json.Unmarshal(rawData, &wrapped); err == nil && len(wrapped.Teams) > 0 {
		return wrapped.Teams, nil
	}

	// Try parsing as a flat array (e.g. from GitHub CDN or local fallback)
	var flat []Team
	if err := json.Unmarshal(rawData, &flat); err == nil && len(flat) > 0 {
		return flat, nil
	}

	return nil, fmt.Errorf("failed to parse teams in either wrapped or flat array format")
}

// parseGames tries to decode match data from either wrapped or flat JSON array formats
func parseGames(rawData []byte) ([]Match, error) {
	// Try parsing as the API's wrapped response first
	var wrapped FetchGamesResponse
	if err := json.Unmarshal(rawData, &wrapped); err == nil && len(wrapped.Games) > 0 {
		return wrapped.Games, nil
	}

	// Try parsing as a flat array (e.g. from GitHub CDN or local fallback)
	var flat []Match
	if err := json.Unmarshal(rawData, &flat); err == nil && len(flat) > 0 {
		return flat, nil
	}

	return nil, fmt.Errorf("failed to parse games in either wrapped or flat array format")
}

// FetchTeams retrieves the list of teams from the API, falling back to GitHub CDN and local embed on error
func FetchTeams() ([]Team, error) {
	var teams []Team
	var err error

	// Tier 1: Primary API
	teams, err = fetchTeamsFromURL(teamsAPIURL)
	if err == nil {
		log.Println("Successfully fetched teams from primary API")
		return prepareTeams(teams), nil
	}
	log.Printf("Primary teams API failed: %v. Trying remote fallback...", err)

	// Tier 2: GitHub CDN Fallback
	teams, err = fetchTeamsFromURL(teamsGitHubURL)
	if err == nil {
		log.Println("Successfully fetched teams from GitHub CDN fallback")
		return prepareTeams(teams), nil
	}
	log.Printf("GitHub CDN teams fallback failed: %v. Using local embedded fallback...", err)

	// Tier 3: Local embedded JSON fallback
	teams, err = parseTeams(embeddedTeamsJSON)
	if err == nil {
		log.Println("Successfully loaded teams from local embedded fallback")
		return prepareTeams(teams), nil
	}

	return nil, fmt.Errorf("all team fetching mechanisms failed: %w", err)
}

func fetchTeamsFromURL(url string) ([]Team, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("returned non-OK status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parseTeams(body)
}

func prepareTeams(teams []Team) []Team {
	// Initialize Elos for each team based on their baseline
	for i := range teams {
		teams[i].InitialElo = GetStartingElo(teams[i].NameEn)
		teams[i].Elo = teams[i].InitialElo
	}
	return teams
}

// FetchGames retrieves the list of matches from the API, falling back to GitHub CDN and local embed on error
func FetchGames() ([]Match, error) {
	var games []Match
	var err error

	// Tier 1: Primary API
	games, err = fetchGamesFromURL(gamesAPIURL)
	if err == nil {
		log.Println("Successfully fetched games from primary API")
		return games, nil
	}
	log.Printf("Primary games API failed: %v. Trying remote fallback...", err)

	// Tier 2: GitHub CDN Fallback
	games, err = fetchGamesFromURL(gamesGitHubURL)
	if err == nil {
		log.Println("Successfully fetched games from GitHub CDN fallback")
		return games, nil
	}
	log.Printf("GitHub CDN games fallback failed: %v. Using local embedded fallback...", err)

	// Tier 3: Local embedded JSON fallback
	games, err = parseGames(embeddedGamesJSON)
	if err == nil {
		log.Println("Successfully loaded games from local embedded fallback")
		return games, nil
	}

	return nil, fmt.Errorf("all games fetching mechanisms failed: %w", err)
}

func fetchGamesFromURL(url string) ([]Match, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("returned non-OK status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parseGames(body)
}
