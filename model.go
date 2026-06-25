package main

import (
	"math"
	"sort"
)

// Team represents a national team with its Elo ratings
type Team struct {
	ID            string  `json:"id"`
	NameEn        string  `json:"name_en"`
	Flag          string  `json:"flag"`
	FifaCode      string  `json:"fifa_code"`
	Group         string  `json:"groups"`
	Elo           float64 `json:"elo"`
	InitialElo    float64 `json:"initial_elo"`
	FormIndex     float64 `json:"form_index"`
	NewsSentiment float64 `json:"news_sentiment"`
	FormHistory   []int   `json:"form_history"`
}

// Match represents a World Cup fixture
type Match struct {
	ID              string `json:"id"`
	HomeTeamID      string `json:"home_team_id"`
	AwayTeamID      string `json:"away_team_id"`
	HomeScore       string `json:"home_score"`
	AwayScore       string `json:"away_score"`
	Finished        string `json:"finished"` // "TRUE" or "FALSE"
	Group           string `json:"group"`    // e.g. "A", "R32", "R16", "QF", "SF", "FINAL"
	Matchday        string `json:"matchday"`
	LocalDate       string `json:"local_date"`
	Type            string `json:"type"` // "group", "r32", "r16", "qf", "sf", "third", "final"
	HomeTeamNameEn  string `json:"home_team_name_en"`
	AwayTeamNameEn  string `json:"away_team_name_en"`
	HomeTeamLabel   string `json:"home_team_label,omitempty"`
	AwayTeamLabel   string `json:"away_team_label,omitempty"`
	HomeScorers     string `json:"home_scorers,omitempty"`
	AwayScorers     string `json:"away_scorers,omitempty"`
	TimeElapsed     string `json:"time_elapsed"`
}

// ScoreProbability represents the probability of a specific scoreline
type ScoreProbability struct {
	HomeGoals int     `json:"home_goals"`
	AwayGoals int     `json:"away_goals"`
	Prob      float64 `json:"prob"`
}

// MatchPrediction contains the calculated outcome probabilities for a match
type MatchPrediction struct {
	HomeTeamName      string             `json:"home_team_name"`
	AwayTeamName      string             `json:"away_team_name"`
	HomeElo           float64            `json:"home_elo"`
	AwayElo           float64            `json:"away_elo"`
	ExpectedHomeGoals float64            `json:"expected_home_goals"`
	ExpectedAwayGoals float64            `json:"expected_away_goals"`
	ProbHomeWin       float64            `json:"prob_home_win"`
	ProbDraw          float64            `json:"prob_draw"`
	ProbAwayWin       float64            `json:"prob_away_win"`
	ProbHomeQualify   float64            `json:"prob_home_qualify"`
	ProbAwayQualify   float64            `json:"prob_away_qualify"`
	TopScores         []ScoreProbability `json:"top_scores"`
}

// StartingElos maps team English names from the API to their baseline Elo rating
var StartingElos = map[string]float64{
	"Argentina":                        1877,
	"Spain":                            1875,
	"France":                           1871,
	"England":                          1828,
	"Portugal":                         1768,
	"Brazil":                           1766,
	"Morocco":                          1755,
	"Netherlands":                      1754,
	"Belgium":                          1742,
	"Germany":                          1736,
	"Croatia":                          1715,
	"Colombia":                         1698,
	"Mexico":                           1687, // Host
	"Senegal":                          1684,
	"Uruguay":                          1673,
	"United States":                    1671, // Host
	"Japan":                            1662,
	"Switzerland":                      1650,
	"Iran":                             1620,
	"Turkey":                           1610,
	"Ecuador":                          1600,
	"Austria":                          1590,
	"South Korea":                      1585,
	"Australia":                        1575,
	"Algeria":                          1565,
	"Egypt":                            1560,
	"Canada":                           1550, // Host
	"Norway":                           1545,
	"Ivory Coast":                      1530,
	"Panama":                           1525,
	"Sweden":                           1515,
	"Czech Republic":                   1500,
	"Paraguay":                         1490,
	"Scotland":                         1485,
	"Tunisia":                          1475,
	"Democratic Republic of the Congo": 1470,
	"Uzbekistan":                       1455,
	"Qatar":                            1445,
	"Iraq":                             1440,
	"Saudi Arabia":                     1420,
	"Cape Verde":                       1410,
	"Jordan":                           1400,
	"Ghana":                            1390,
	"Bosnia and Herzegovina":           1380,
	"New Zealand":                      1320,
	"Haiti":                            1310,
	"Curaçao":                          1300,
	"South Africa":                     1430,
}

// GetStartingElo returns the starting Elo for a team name, defaulting to 1400 if unknown
func GetStartingElo(name string) float64 {
	if elo, ok := StartingElos[name]; ok {
		return elo
	}
	return 1400.0
}

// GetAdjustedElos applies Home Advantage to host nations
func GetAdjustedElos(homeTeam, awayTeam string, homeElo, awayElo float64) (float64, float64) {
	adjHome := homeElo
	adjAway := awayElo

	// +75 Elo points boost if host is the home team
	if homeTeam == "United States" || homeTeam == "Mexico" || homeTeam == "Canada" {
		adjHome += 75.0
	}

	return adjHome, adjAway
}

// UpdateElo updates team Elo ratings based on a match result
func UpdateElo(homeElo, awayElo float64, homeScore, awayScore int, isKnockout bool) (float64, float64) {
	// Standard Elo win expectancy formula
	expectedHome := 1.0 / (math.Pow(10.0, -(homeElo-awayElo)/400.0) + 1.0)
	expectedAway := 1.0 - expectedHome

	// Actual outcome: 1.0 = Home Win, 0.5 = Draw, 0.0 = Away Win
	var actualHome float64
	if homeScore > awayScore {
		actualHome = 1.0
	} else if homeScore < awayScore {
		actualHome = 0.0
	} else {
		actualHome = 0.5
	}
	actualAway := 1.0 - actualHome

	// K-factor: 50 for group stage, 60 for knockout stages (matching FIFA weights)
	kFactor := 50.0
	if isKnockout {
		kFactor = 60.0
	}

	newHomeElo := homeElo + kFactor*(actualHome-expectedHome)
	newAwayElo := awayElo + kFactor*(actualAway-expectedAway)

	return newHomeElo, newAwayElo
}

// poissonProb calculates the Poisson probability: (lambda^k * e^-lambda) / k!
func poissonProb(lambda float64, k int) float64 {
	if lambda <= 0 {
		if k == 0 {
			return 1.0
		}
		return 0.0
	}
	// k! calculation
	factorial := 1.0
	for i := 1; i <= k; i++ {
		factorial *= float64(i)
	}
	return (math.Pow(lambda, float64(k)) * math.Exp(-lambda)) / factorial
}

// CalculateFormIndex computes a rolling 3-game form score between 0.0 and 1.0
func CalculateFormIndex(history []int) float64 {
	if len(history) == 0 {
		return 0.5
	}
	start := 0
	if len(history) > 3 {
		start = len(history) - 3
	}
	lastGames := history[start:]
	sum := 0
	for _, pts := range lastGames {
		sum += pts
	}
	maxPoints := 3 * len(lastGames)
	return float64(sum) / float64(maxPoints)
}

// PredictMatch predicts outcomes between two teams, adjusting expectations for Elo, Home Advantage, Form, and News Sentiment
func PredictMatch(homeTeam, awayTeam string, homeElo, awayElo float64, homeForm, awayForm float64, homeSent, awaySent float64, isKnockout bool) MatchPrediction {
	adjHomeElo, adjAwayElo := GetAdjustedElos(homeTeam, awayTeam, homeElo, awayElo)

	// Base expectations from Elo
	dr := adjHomeElo - adjAwayElo
	lambdaHome := 1.35 * math.Exp(0.5*dr/400.0)
	lambdaAway := 1.35 * math.Exp(-0.5*dr/400.0)

	// Form adjustments (up to +/-20% expected goal rate)
	lambdaHome = lambdaHome * (1.0 + 0.20*(homeForm-awayForm))
	lambdaAway = lambdaAway * (1.0 - 0.20*(homeForm-awayForm))

	// News sentiment adjustments (up to +/-10% expected goal rate)
	lambdaHome = lambdaHome * (1.0 + 0.10*homeSent)
	lambdaAway = lambdaAway * (1.0 + 0.10*awaySent)

	// Compute scoreline probability matrix (up to 9 goals)
	const maxGoals = 9
	var probHomeWin, probDraw, probAwayWin float64
	var allScores []ScoreProbability

	for h := 0; h <= maxGoals; h++ {
		probH := poissonProb(lambdaHome, h)
		for a := 0; a <= maxGoals; a++ {
			probA := poissonProb(lambdaAway, a)
			probScore := probH * probA

			if h > a {
				probHomeWin += probScore
			} else if h < a {
				probAwayWin += probScore
			} else {
				probDraw += probScore
			}

			allScores = append(allScores, ScoreProbability{
				HomeGoals: h,
				AwayGoals: a,
				Prob:      probScore,
			})
		}
	}

	// Normalize probabilities
	total := probHomeWin + probDraw + probAwayWin
	if total > 0 {
		probHomeWin /= total
		probDraw /= total
		probAwayWin /= total
	}

	// Sort scorelines by probability
	sort.Slice(allScores, func(i, j int) bool {
		return allScores[i].Prob > allScores[j].Prob
	})

	topScores := allScores[:5]

	// Knockout stage
	var probHomeQualify, probAwayQualify float64
	if isKnockout {
		eloDiffWeight := 0.5 + (dr / 2000.0)
		if eloDiffWeight > 0.85 {
			eloDiffWeight = 0.85
		} else if eloDiffWeight < 0.15 {
			eloDiffWeight = 0.15
		}
		probHomeQualify = probHomeWin + eloDiffWeight*probDraw
		probAwayQualify = probAwayWin + (1.0-eloDiffWeight)*probDraw
	} else {
		probHomeQualify = probHomeWin
		probAwayQualify = probAwayWin
	}

	return MatchPrediction{
		HomeTeamName:      homeTeam,
		AwayTeamName:      awayTeam,
		HomeElo:           homeElo,
		AwayElo:           awayElo,
		ExpectedHomeGoals: lambdaHome,
		ExpectedAwayGoals: lambdaAway,
		ProbHomeWin:       probHomeWin,
		ProbDraw:          probDraw,
		ProbAwayWin:       probAwayWin,
		ProbHomeQualify:   probHomeQualify,
		ProbAwayQualify:   probAwayQualify,
		TopScores:         topScores,
	}
}
