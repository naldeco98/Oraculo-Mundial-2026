package main

import (
	"math"
	"testing"
)

func TestGetStartingElo(t *testing.T) {
	// Test known team
	eloArg := GetStartingElo("Argentina")
	if eloArg != 1877 {
		t.Errorf("Expected Argentina starting Elo to be 1877, got %v", eloArg)
	}

	// Test default team
	eloDefault := GetStartingElo("Unknown Team")
	if eloDefault != 1400 {
		t.Errorf("Expected unknown team Elo to be 1400, got %v", eloDefault)
	}
}

func TestGetAdjustedElos(t *testing.T) {
	// Host home advantage check
	adjHome, adjAway := GetAdjustedElos("United States", "Argentina", 1600, 1800)
	if adjHome != 1675 {
		t.Errorf("Expected United States adjusted Elo to be 1675 (1600 + 75), got %v", adjHome)
	}
	if adjAway != 1800 {
		t.Errorf("Expected Argentina adjusted Elo to remain 1800, got %v", adjAway)
	}

	// Non-host neutral game
	adjHome2, adjAway2 := GetAdjustedElos("Spain", "France", 1850, 1850)
	if adjHome2 != 1850 || adjAway2 != 1850 {
		t.Errorf("Expected neutral game Elos to remain unchanged, got %v and %v", adjHome2, adjAway2)
	}
}

func TestUpdateElo(t *testing.T) {
	// Standard game draw (equal strength)
	newHome, newAway := UpdateElo(1500, 1500, 1, 1, false)
	// Expected draw outcome: actual = 0.5, expected = 0.5. No change in ratings.
	if newHome != 1500 || newAway != 1500 {
		t.Errorf("Expected draw of equal strength teams to keep ratings unchanged, got %v and %v", newHome, newAway)
	}

	// Standard game win (equal strength, group stage K=50)
	newHome2, newAway2 := UpdateElo(1600, 1600, 2, 0, false)
	// expected = 0.5, actual = 1.0. change = 50 * 0.5 = 25.
	if newHome2 != 1625 {
		t.Errorf("Expected winning team Elo to increase by 25 to 1625, got %v", newHome2)
	}
	if newAway2 != 1575 {
		t.Errorf("Expected losing team Elo to decrease by 25 to 1575, got %v", newAway2)
	}

	// Knockout game win (equal strength, K=60)
	newHome3, newAway3 := UpdateElo(1600, 1600, 2, 0, true)
	// expected = 0.5, actual = 1.0. change = 60 * 0.5 = 30.
	if newHome3 != 1630 {
		t.Errorf("Expected winning team Elo to increase by 30 to 1630, got %v", newHome3)
	}
	if newAway3 != 1570 {
		t.Errorf("Expected losing team Elo to decrease by 30 to 1570, got %v", newAway3)
	}
}

func TestCalculateFormIndex(t *testing.T) {
	// 3 games: 3 wins = 9 points. Form = 9 / 9 = 1.0
	formWin := CalculateFormIndex([]int{3, 3, 3})
	if formWin != 1.0 {
		t.Errorf("Expected 3 wins to have form 1.0, got %v", formWin)
	}

	// 3 games: 3 draws = 3 points. Form = 3 / 9 = 0.3333
	formDraw := CalculateFormIndex([]int{1, 1, 1})
	if math.Abs(formDraw-0.3333) > 0.001 {
		t.Errorf("Expected 3 draws to have form 0.3333, got %v", formDraw)
	}

	// 5 games: last 3 games are Loss (0), Win (3), Win (3) = 6 points. Form = 6 / 9 = 0.6667
	formMix := CalculateFormIndex([]int{3, 1, 0, 3, 3})
	if math.Abs(formMix-0.6667) > 0.001 {
		t.Errorf("Expected mix history to have form 0.6667, got %v", formMix)
	}

	// 0 games should default to 0.5
	formEmpty := CalculateFormIndex([]int{})
	if formEmpty != 0.5 {
		t.Errorf("Expected empty history to default to 0.5, got %v", formEmpty)
	}
}

func TestPredictMatch(t *testing.T) {
	// Equal strength teams, no home advantage, equal form, neutral news
	pred := PredictMatch("Spain", "France", 1850, 1850, 0.5, 0.5, 0.0, 0.0, false)

	// Expected goals should be equal
	if pred.ExpectedHomeGoals != pred.ExpectedAwayGoals {
		t.Errorf("Expected equal expected goals for equal teams, got Home: %v, Away: %v", pred.ExpectedHomeGoals, pred.ExpectedAwayGoals)
	}

	// Sum of probabilities should be close to 1.0
	sum := pred.ProbHomeWin + pred.ProbDraw + pred.ProbAwayWin
	if math.Abs(sum-1.0) > 0.0001 {
		t.Errorf("Expected probabilities to sum to 1.0, got %v", sum)
	}

	// Win probabilities should be equal for equal teams
	if math.Abs(pred.ProbHomeWin-pred.ProbAwayWin) > 0.0001 {
		t.Errorf("Expected equal win probabilities for equal teams, got Home: %v, Away: %v", pred.ProbHomeWin, pred.ProbAwayWin)
	}

	// Spain is stronger than Saudi Arabia
	predStronger := PredictMatch("Spain", "Saudi Arabia", 1875, 1420, 0.5, 0.5, 0.0, 0.0, false)
	if predStronger.ProbHomeWin <= predStronger.ProbAwayWin {
		t.Errorf("Expected Spain to have higher win probability than Saudi Arabia, got Home: %v, Away: %v", predStronger.ProbHomeWin, predStronger.ProbAwayWin)
	}

	// Test form adjustment (Spain in peak form, France in bad form)
	predForm := PredictMatch("Spain", "France", 1850, 1850, 1.0, 0.0, 0.0, 0.0, false)
	if predForm.ExpectedHomeGoals <= predForm.ExpectedAwayGoals {
		t.Errorf("Expected Spain (form 1.0) to have more expected goals than France (form 0.0), got Home: %v, Away: %v", predForm.ExpectedHomeGoals, predForm.ExpectedAwayGoals)
	}

	// Test news sentiment adjustment (Spain positive news, France negative news)
	predNews := PredictMatch("Spain", "France", 1850, 1850, 0.5, 0.5, 0.5, -0.5, false)
	if predNews.ExpectedHomeGoals <= predNews.ExpectedAwayGoals {
		t.Errorf("Expected Spain (news 0.5) to have more expected goals than France (news -0.5), got Home: %v, Away: %v", predNews.ExpectedHomeGoals, predNews.ExpectedAwayGoals)
	}

	// Test knockout qualify probabilities
	predKO := PredictMatch("Spain", "France", 1850, 1850, 0.5, 0.5, 0.0, 0.0, true)
	sumKO := predKO.ProbHomeQualify + predKO.ProbAwayQualify
	if math.Abs(sumKO-1.0) > 0.0001 {
		t.Errorf("Expected qualify probabilities to sum to 1.0, got %v", sumKO)
	}
	if math.Abs(predKO.ProbHomeQualify-0.5) > 0.0001 {
		t.Errorf("Expected 50%% qualify chance for equal teams in knockout, got %v", predKO.ProbHomeQualify)
	}
}
