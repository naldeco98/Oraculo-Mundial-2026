package main

import (
	"testing"
)

func TestParseTeams(t *testing.T) {
	// Test wrapped JSON format
	wrappedJSON := []byte(`{"teams": [{"id": "1", "name_en": "Mexico", "groups": "A"}]}`)
	teams, err := parseTeams(wrappedJSON)
	if err != nil {
		t.Fatalf("Failed to parse wrapped teams: %v", err)
	}
	if len(teams) != 1 || teams[0].NameEn != "Mexico" {
		t.Errorf("Unexpected teams output from wrapped: %+v", teams)
	}

	// Test flat array JSON format
	flatJSON := []byte(`[{"id": "2", "name_en": "Canada", "groups": "A"}]`)
	teams, err = parseTeams(flatJSON)
	if err != nil {
		t.Fatalf("Failed to parse flat teams: %v", err)
	}
	if len(teams) != 1 || teams[0].NameEn != "Canada" {
		t.Errorf("Unexpected teams output from flat: %+v", teams)
	}

	// Test invalid JSON format
	invalidJSON := []byte(`{invalid}`)
	_, err = parseTeams(invalidJSON)
	if err == nil {
		t.Error("Expected error when parsing invalid JSON, got nil")
	}
}

func TestParseGames(t *testing.T) {
	// Test wrapped JSON format
	wrappedJSON := []byte(`{"games": [{"id": "1", "home_team_id": "1", "away_team_id": "2", "finished": "FALSE"}]}`)
	matches, err := parseGames(wrappedJSON)
	if err != nil {
		t.Fatalf("Failed to parse wrapped games: %v", err)
	}
	if len(matches) != 1 || matches[0].ID != "1" {
		t.Errorf("Unexpected matches output from wrapped: %+v", matches)
	}

	// Test flat array JSON format
	flatJSON := []byte(`[{"id": "2", "home_team_id": "3", "away_team_id": "4", "finished": "TRUE"}]`)
	matches, err = parseGames(flatJSON)
	if err != nil {
		t.Fatalf("Failed to parse flat games: %v", err)
	}
	if len(matches) != 1 || matches[0].ID != "2" {
		t.Errorf("Unexpected matches output from flat: %+v", matches)
	}

	// Test invalid JSON format
	invalidJSON := []byte(`{invalid}`)
	_, err = parseGames(invalidJSON)
	if err == nil {
		t.Error("Expected error when parsing invalid JSON, got nil")
	}
}

func TestEmbeddedFallbacks(t *testing.T) {
	// Test that embedded fallback bytes are valid and can be parsed
	teams, err := parseTeams(embeddedTeamsJSON)
	if err != nil {
		t.Fatalf("Failed to parse embedded teams fallback: %v", err)
	}
	if len(teams) != 48 {
		t.Errorf("Expected 48 teams in fallback, got %d", len(teams))
	}

	matches, err := parseGames(embeddedGamesJSON)
	if err != nil {
		t.Fatalf("Failed to parse embedded games fallback: %v", err)
	}
	if len(matches) != 104 {
		t.Errorf("Expected 104 matches in fallback, got %d", len(matches))
	}
}

func TestFetchFallbackFlow(t *testing.T) {
	// Execute the fetch flow. Since the primary API is currently failing (returning 502/504),
	// this will test the fallback path to GitHub raw CDN or local embedded JSON.
	teams, err := FetchTeams()
	if err != nil {
		t.Fatalf("FetchTeams failed: %v", err)
	}
	if len(teams) != 48 {
		t.Errorf("Expected 48 teams, got %d", len(teams))
	}

	games, err := FetchGames()
	if err != nil {
		t.Fatalf("FetchGames failed: %v", err)
	}
	if len(games) != 104 {
		t.Errorf("Expected 104 games, got %d", len(games))
	}
}
