package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// AppState holds the current thread-safe state of the application
type AppState struct {
	sync.RWMutex
	Teams          []Team                 `json:"teams"`
	Matches        []Match                `json:"matches"`
	Predictions    []MatchPrediction      `json:"predictions"`
	SimResults     []TeamSimResultsPublic `json:"sim_results"`
	LastUpdated    time.Time              `json:"last_updated"`
	IsUpdating     bool                   `json:"is_updating"`
}

var state = &AppState{}

// StartStateUpdater starts a background goroutine to periodically update live data
func StartStateUpdater(interval time.Duration) {
	// First update synchronously to ensure we have data on startup
	UpdateAppState()

	// Start background news sentiment scraper
	StartNewsBackgroundUpdater(func() []Team {
		state.RLock()
		defer state.RUnlock()
		return state.Teams
	})

	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			UpdateAppState()
		}
	}()
}

// UpdateAppState fetches latest API data, updates Elo ratings chronologically, and runs simulations
func UpdateAppState() {
	state.Lock()
	if state.IsUpdating {
		state.Unlock()
		return
	}
	state.IsUpdating = true
	state.Unlock()

	defer func() {
		state.Lock()
		state.IsUpdating = false
		state.Unlock()
	}()

	log.Println("Updating application state from API...")

	// 1. Fetch Teams
	apiTeams, err := FetchTeams()
	if err != nil {
		log.Printf("Error fetching teams: %v", err)
		return
	}

	// 2. Fetch Games
	apiGames, err := FetchGames()
	if err != nil {
		log.Printf("Error fetching games: %v", err)
		return
	}

	// Make map of teams by ID for quick access
	teamsMap := make(map[string]*Team)
	for i := range apiTeams {
		teamsMap[apiTeams[i].ID] = &apiTeams[i]
	}

	// Helper to resolve team names by ID
	getTeamName := func(id string) string {
		if t, ok := teamsMap[id]; ok {
			return t.NameEn
		}
		return ""
	}

	// We must sort games chronologically by ID to calculate Elo updates correctly
	sortMatchesByID(apiGames)

	// Clone starting Elos to calculate chronological updates
	currentElos := make(map[string]float64)
	for _, t := range apiTeams {
		currentElos[t.ID] = t.InitialElo
	}

	// Track rolling points history for form index calculation
	pointsHistory := make(map[string][]int)
	for _, t := range apiTeams {
		pointsHistory[t.ID] = []int{}
	}

	var predictions []MatchPrediction

	// Replay finished matches chronologically and update Elos
	for i, m := range apiGames {
		isKnockout := m.Type != "group"

		homeID := m.HomeTeamID
		awayID := m.AwayTeamID

		homeName := m.HomeTeamNameEn
		awayName := m.AwayTeamNameEn

		if homeName == "" && homeID != "0" && homeID != "" {
			homeName = getTeamName(homeID)
		}
		if awayName == "" && awayID != "0" && awayID != "" {
			awayName = getTeamName(awayID)
		}

		// Calculate prediction using Elo, form, and sentiment *before* the match is played
		var pred MatchPrediction
		hasTeams := homeName != "" && awayName != "" && homeID != "0" && awayID != "0"

		if hasTeams {
			homeElo := currentElos[homeID]
			awayElo := currentElos[awayID]

			// Calculate form indices based on matches played BEFORE this one
			homeForm := CalculateFormIndex(pointsHistory[homeID])
			awayForm := CalculateFormIndex(pointsHistory[awayID])

			// Get news sentiment scores
			homeSent := GetCachedNews(homeName).Sentiment
			awaySent := GetCachedNews(awayName).Sentiment

			pred = PredictMatch(homeName, awayName, homeElo, awayElo, homeForm, awayForm, homeSent, awaySent, isKnockout)
		} else {
			// TBD prediction placeholder
			pred = MatchPrediction{
				HomeTeamName: m.HomeTeamLabel,
				AwayTeamName: m.AwayTeamLabel,
			}
		}
		predictions = append(predictions, pred)

		// Check if match is finished in the real world
		finished := m.Finished == "TRUE" || m.TimeElapsed == "finished" || m.TimeElapsed == "Finished"
		if finished && hasTeams {
			homeScore, errH := strconv.Atoi(m.HomeScore)
			awayScore, errA := strconv.Atoi(m.AwayScore)

			if errH == nil && errA == nil {
				// Update live Elo ratings
				newHome, newAway := UpdateElo(currentElos[homeID], currentElos[awayID], homeScore, awayScore, isKnockout)
				currentElos[homeID] = newHome
				currentElos[awayID] = newAway

				// Update points history
				if homeScore > awayScore {
					pointsHistory[homeID] = append(pointsHistory[homeID], 3)
					pointsHistory[awayID] = append(pointsHistory[awayID], 0)
				} else if homeScore < awayScore {
					pointsHistory[homeID] = append(pointsHistory[homeID], 0)
					pointsHistory[awayID] = append(pointsHistory[awayID], 3)
				} else {
					pointsHistory[homeID] = append(pointsHistory[homeID], 1)
					pointsHistory[awayID] = append(pointsHistory[awayID], 1)
				}
			}
		}

		// Save names back to the match if they were blank but resolved
		if apiGames[i].HomeTeamNameEn == "" && homeName != "" {
			apiGames[i].HomeTeamNameEn = homeName
		}
		if apiGames[i].AwayTeamNameEn == "" && awayName != "" {
			apiGames[i].AwayTeamNameEn = awayName
		}
	}

	// Update team details in our final array to reflect current live ratings, form, and sentiment
	for i := range apiTeams {
		t := &apiTeams[i]
		t.Elo = currentElos[t.ID]
		t.FormIndex = CalculateFormIndex(pointsHistory[t.ID])
		t.NewsSentiment = GetCachedNews(t.NameEn).Sentiment
		t.FormHistory = pointsHistory[t.ID]
	}

	// 3. Run Monte Carlo Simulation (10,000 runs)
	log.Println("Running Monte Carlo tournament simulation (10,000 iterations)...")
	simResults := RunTournamentSimulation(apiTeams, apiGames, 10000)
	log.Println("Simulation completed successfully.")

	// Save to AppState
	state.Lock()
	state.Teams = apiTeams
	state.Matches = apiGames
	state.Predictions = predictions
	state.SimResults = simResults
	state.LastUpdated = time.Now()
	state.Unlock()

	log.Printf("State updated successfully. %d matches, %d teams.", len(apiGames), len(apiTeams))
}

// Helpers
func sortMatchesByID(matches []Match) {
	// Simple sorting helper
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			idI, _ := strconv.Atoi(matches[i].ID)
			idJ, _ := strconv.Atoi(matches[j].ID)
			if idI > idJ {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}
}

// HTTP API Handlers

// handleGetState returns teams and stats
func handleGetState(w http.ResponseWriter, r *http.Request) {
	state.RLock()
	defer state.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(state)
}

// handleGetMatches returns games with predictions
func handleGetMatches(w http.ResponseWriter, r *http.Request) {
	state.RLock()
	defer state.RUnlock()

	type MatchWithPred struct {
		Match
		Prediction MatchPrediction `json:"prediction"`
	}

	var results []MatchWithPred
	for i := range state.Matches {
		pred := MatchPrediction{}
		if i < len(state.Predictions) {
			pred = state.Predictions[i]
		}
		results = append(results, MatchWithPred{
			Match:      state.Matches[i],
			Prediction: pred,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(results)
}

// handleGetSimulation returns cached simulation results
func handleGetSimulation(w http.ResponseWriter, r *http.Request) {
	state.RLock()
	defer state.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(state.SimResults)
}

// handleCustomPredict calculates predictions for two arbitrary teams
func handleCustomPredict(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	homeName := r.URL.Query().Get("home")
	awayName := r.URL.Query().Get("away")
	koParam := r.URL.Query().Get("knockout")

	if homeName == "" || awayName == "" {
		http.Error(w, `{"error": "Missing home or away team parameters"}`, http.StatusBadRequest)
		return
	}

	state.RLock()
	defer state.RUnlock()

	// Find teams in state to get their current live Elo ratings and form/sentiment index
	var homeElo, awayElo float64
	homeForm, awayForm := 0.5, 0.5
	var homeSent, awaySent float64
	var foundHome, foundAway bool

	for _, t := range state.Teams {
		if t.NameEn == homeName {
			homeElo = t.Elo
			homeForm = t.FormIndex
			homeSent = t.NewsSentiment
			foundHome = true
		}
		if t.NameEn == awayName {
			awayElo = t.Elo
			awayForm = t.FormIndex
			awaySent = t.NewsSentiment
			foundAway = true
		}
	}

	// Fallback to default if not found in live state
	if !foundHome {
		homeElo = GetStartingElo(homeName)
		homeSent = GetCachedNews(homeName).Sentiment
	}
	if !foundAway {
		awayElo = GetStartingElo(awayName)
		awaySent = GetCachedNews(awayName).Sentiment
	}

	isKnockout := koParam == "true" || koParam == "1"

	pred := PredictMatch(homeName, awayName, homeElo, awayElo, homeForm, awayForm, homeSent, awaySent, isKnockout)
	json.NewEncoder(w).Encode(pred)
}

// handleGetTeamNews fetches and returns news headlines and sentiment for a team
func handleGetTeamNews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	teamName := r.URL.Query().Get("team")
	if teamName == "" {
		http.Error(w, `{"error": "Missing team parameter"}`, http.StatusBadRequest)
		return
	}

	// Fetch/Cache Google News
	tn, err := FetchAndCacheTeamNews(teamName)
	if err != nil {
		tn = GetCachedNews(teamName)
	}

	json.NewEncoder(w).Encode(tn)
}

// SetupHTTPServer configures endpoints and static serving
func SetupHTTPServer(port int) *http.Server {
	mux := http.NewServeMux()

	// Serve static files
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	// API endpoints
	mux.HandleFunc("/api/state", handleGetState)
	mux.HandleFunc("/api/matches", handleGetMatches)
	mux.HandleFunc("/api/simulation", handleGetSimulation)
	mux.HandleFunc("/api/predict", handleCustomPredict)
	mux.HandleFunc("/api/news", handleGetTeamNews)

	server := &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", port),
		Handler: mux,
	}

	return server
}
