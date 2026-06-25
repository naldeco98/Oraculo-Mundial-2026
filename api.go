package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	teamsAPIURL = "https://worldcup26.ir/get/teams"
	gamesAPIURL = "https://worldcup26.ir/get/games"
)

// FetchTeamsResponse is the JSON wrapper for the teams endpoint
type FetchTeamsResponse struct {
	Teams []Team `json:"teams"`
}

// FetchGamesResponse is the JSON wrapper for the games endpoint
type FetchGamesResponse struct {
	Games []Match `json:"games"`
}

// FetchTeams retrieves the list of teams from the API
func FetchTeams() ([]Team, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(teamsAPIURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch teams: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("teams API returned non-OK status: %s", resp.Status)
	}

	var data FetchTeamsResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode teams: %w", err)
	}

	// Initialize Elos for each team based on their baseline
	for i := range data.Teams {
		data.Teams[i].InitialElo = GetStartingElo(data.Teams[i].NameEn)
		data.Teams[i].Elo = data.Teams[i].InitialElo
	}

	return data.Teams, nil
}

// FetchGames retrieves the list of matches from the API
func FetchGames() ([]Match, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(gamesAPIURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch games: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("games API returned non-OK status: %s", resp.Status)
	}

	var data FetchGamesResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode games: %w", err)
	}

	return data.Games, nil
}
