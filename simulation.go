package main

import (
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TeamSimStats tracks the simulation occurrences for a team
type TeamSimStats struct {
	TeamID        string
	TeamName      string
	Flag          string
	FifaCode      string
	Group         string
	CountR32      int
	CountR16      int
	CountQF       int
	CountSF       int
	CountFinal    int
	CountChampion int
}

// TeamSimResultsPublic is the external JSON structure for the API
type TeamSimResultsPublic struct {
	TeamID        string  `json:"team_id"`
	TeamName      string  `json:"team_name"`
	Flag          string  `json:"flag"`
	FifaCode      string  `json:"fifa_code"`
	Group         string  `json:"group"`
	ProbR32       float64 `json:"prob_r32"`
	ProbR16       float64 `json:"prob_r16"`
	ProbQF        float64 `json:"prob_qf"`
	ProbSF        float64 `json:"prob_sf"`
	ProbFinal     float64 `json:"prob_final"`
	ProbChampion  float64 `json:"prob_champion"`
}

// GroupStanding represents a team's status in group stage standings
type GroupStanding struct {
	TeamID      string
	TeamName    string
	Points      int
	GoalDiff    int
	GoalsScored int
	Elo         float64
}

// Helper to draw a Poisson random number
func poissonRandom(lambda float64, r *rand.Rand) int {
	L := math.Exp(-lambda)
	k := 0
	p := 1.0
	for p > L {
		k++
		p *= r.Float64()
	}
	return k - 1
}

// RunTournamentSimulation runs N simulations of the remaining World Cup matches
func RunTournamentSimulation(teams []Team, matches []Match, iterations int) []TeamSimResultsPublic {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Initialize stats map
	stats := make(map[string]*TeamSimStats)
	for _, t := range teams {
		stats[t.ID] = &TeamSimStats{
			TeamID:   t.ID,
			TeamName: t.NameEn,
			Flag:     t.Flag,
			FifaCode: t.FifaCode,
			Group:    t.Group,
		}
	}

	// We need to sort matches by ID (chronological order)
	// Create a copy of matches we can sort
	sortedMatches := make([]Match, len(matches))
	copy(sortedMatches, matches)
	sort.Slice(sortedMatches, func(i, j int) bool {
		idI, _ := strconv.Atoi(sortedMatches[i].ID)
		idJ, _ := strconv.Atoi(sortedMatches[j].ID)
		return idI < idJ
	})

	// Pre-parse match finished states in the real tournament to know where the simulation starts
	baseElos := make(map[string]float64)
	for _, t := range teams {
		baseElos[t.ID] = t.Elo
	}

	// Pre-populate baseHistory for all teams from already finished games in the real world
	baseHistory := make(map[string][]int)
	for _, t := range teams {
		baseHistory[t.ID] = []int{}
	}

	for _, m := range sortedMatches {
		finished := m.Finished == "TRUE" || m.TimeElapsed == "finished" || m.TimeElapsed == "Finished"
		hasTeams := m.HomeTeamID != "" && m.HomeTeamID != "0" && m.AwayTeamID != "" && m.AwayTeamID != "0"
		if finished && hasTeams {
			hScore, errH := strconv.Atoi(m.HomeScore)
			aScore, errA := strconv.Atoi(m.AwayScore)
			if errH == nil && errA == nil {
				if hScore > aScore {
					baseHistory[m.HomeTeamID] = append(baseHistory[m.HomeTeamID], 3)
					baseHistory[m.AwayTeamID] = append(baseHistory[m.AwayTeamID], 0)
				} else if hScore < aScore {
					baseHistory[m.HomeTeamID] = append(baseHistory[m.HomeTeamID], 0)
					baseHistory[m.AwayTeamID] = append(baseHistory[m.AwayTeamID], 3)
				} else {
					baseHistory[m.HomeTeamID] = append(baseHistory[m.HomeTeamID], 1)
					baseHistory[m.AwayTeamID] = append(baseHistory[m.AwayTeamID], 1)
				}
			}
		}
	}

	for i := 0; i < iterations; i++ {
		// Track furthest stage reached in this simulation run
		maxStage := make(map[string]int)
		setStage := func(teamID string, stage int) {
			if maxStage[teamID] < stage {
				maxStage[teamID] = stage
			}
		}

		// Clone Elos for this simulation run
		simElos := make(map[string]float64)
		for k, v := range baseElos {
			simElos[k] = v
		}

		// Clone form history for this simulation run
		simHistory := make(map[string][]int)
		for k, v := range baseHistory {
			clonedHistory := make([]int, len(v))
			copy(clonedHistory, v)
			simHistory[k] = clonedHistory
		}

		// Track simulated match scores and winners
		// Key: match ID, Value: winning team ID (or home/away score)
		matchWinners := make(map[string]string)
		matchLosers := make(map[string]string)

		// Group standings tracking
		groupStandings := make(map[string]map[string]*GroupStanding)
		for _, t := range teams {
			g := t.Group
			if g == "" {
				continue
			}
			if _, ok := groupStandings[g]; !ok {
				groupStandings[g] = make(map[string]*GroupStanding)
			}
			groupStandings[g][t.ID] = &GroupStanding{
				TeamID:   t.ID,
				TeamName: t.NameEn,
				Elo:      simElos[t.ID],
			}
		}

		// Simulating matches in order
		for _, m := range sortedMatches {
			isKnockout := m.Type != "group"

			// Resolve team IDs for this match
			homeID := m.HomeTeamID
			awayID := m.AwayTeamID

			// If home/away team is not set (i.e. "0" or empty), we must resolve it dynamically
			if homeID == "0" || homeID == "" {
				homeID = resolveDynamicTeam(m.HomeTeamLabel, matchWinners, matchLosers, groupStandings, teams, r)
			}
			if awayID == "0" || awayID == "" {
				awayID = resolveDynamicTeam(m.AwayTeamLabel, matchWinners, matchLosers, groupStandings, teams, r)
			}

			// If we still can't resolve teams (e.g. dependent games haven't simulated yet, which shouldn't happen), skip
			if homeID == "" || awayID == "" || homeID == "0" || awayID == "0" {
				continue
			}

			homeName := ""
			awayName := ""
			for _, t := range teams {
				if t.ID == homeID {
					homeName = t.NameEn
				}
				if t.ID == awayID {
					awayName = t.NameEn
				}
			}

			var homeScore, awayScore int
			var finishedInRealWorld = m.Finished == "TRUE" || m.TimeElapsed == "finished" || m.TimeElapsed == "Finished"

			if finishedInRealWorld {
				// Match is already finished in the real world: use real score
				hScore, _ := strconv.Atoi(m.HomeScore)
				aScore, _ := strconv.Atoi(m.AwayScore)
				homeScore = hScore
				awayScore = aScore

				// Note: in the base Elo loop we already updated baseElos.
				// In the simulation, we still apply this to keep standings consistent.
				// We don't update simElos here because baseElos already has it,
				// but let's make sure we update it if it's the first time.
				// Actually, to make it simple and 100% correct, we update the simElo based on the real match.
			} else {
				// Match is NOT finished in the real world: simulate goals using Poisson adjusted for form & news
				adjHomeElo, adjAwayElo := GetAdjustedElos(homeName, awayName, simElos[homeID], simElos[awayID])
				dr := adjHomeElo - adjAwayElo
				lambdaHome := 1.35 * math.Exp(0.5*dr/400.0)
				lambdaAway := 1.35 * math.Exp(-0.5*dr/400.0)

				// Calculate form indices
				homeForm := CalculateFormIndex(simHistory[homeID])
				awayForm := CalculateFormIndex(simHistory[awayID])
				
				// Lookup cached news sentiment
				homeSent := GetCachedNews(homeName).Sentiment
				awaySent := GetCachedNews(awayName).Sentiment

				// Form adjustments (up to +/-20%)
				lambdaHome = lambdaHome * (1.0 + 0.20*(homeForm-awayForm))
				lambdaAway = lambdaAway * (1.0 - 0.20*(homeForm-awayForm))

				// News adjustments (up to +/-10%)
				lambdaHome = lambdaHome * (1.0 + 0.10*homeSent)
				lambdaAway = lambdaAway * (1.0 + 0.10*awaySent)

				homeScore = poissonRandom(lambdaHome, r)
				awayScore = poissonRandom(lambdaAway, r)
			}

			// Update Elos after match
			newHomeElo, newAwayElo := UpdateElo(simElos[homeID], simElos[awayID], homeScore, awayScore, isKnockout)
			simElos[homeID] = newHomeElo
			simElos[awayID] = newAwayElo

			// Update Group Standings if it's a group match
			if !isKnockout {
				g := m.Group
				if g != "" && groupStandings[g] != nil {
					hStand := groupStandings[g][homeID]
					aStand := groupStandings[g][awayID]

					if hStand != nil && aStand != nil {
						hStand.GoalsScored += homeScore
						aStand.GoalsScored += awayScore
						hStand.GoalDiff += (homeScore - awayScore)
						aStand.GoalDiff += (awayScore - homeScore)

						if homeScore > awayScore {
							hStand.Points += 3
						} else if homeScore < awayScore {
							aStand.Points += 3
						} else {
							hStand.Points += 1
							aStand.Points += 1
						}
					}
				}
			}

			// Resolve winner/loser
			winnerID := ""
			loserID := ""
			if homeScore > awayScore {
				winnerID = homeID
				loserID = awayID
			} else if homeScore < awayScore {
				winnerID = awayID
				loserID = homeID
			} else {
				// Draw
				if isKnockout {
					// Knockout match draws are decided by penalties/extra time
					// Prob is slightly weighted by Elo difference
					dr := simElos[homeID] - simElos[awayID]
					homeQualifyProb := 0.5 + (dr / 2000.0)
					if r.Float64() < homeQualifyProb {
						winnerID = homeID
						loserID = awayID
					} else {
						winnerID = awayID
						loserID = homeID
					}
				} else {
					// Group match draw
					winnerID = "draw"
					loserID = "draw"
				}
			}

			matchWinners[m.ID] = winnerID
			matchLosers[m.ID] = loserID

			// Update simulated form history
			if winnerID == homeID {
				simHistory[homeID] = append(simHistory[homeID], 3)
				simHistory[awayID] = append(simHistory[awayID], 0)
			} else if winnerID == awayID {
				simHistory[homeID] = append(simHistory[homeID], 0)
				simHistory[awayID] = append(simHistory[awayID], 3)
			} else {
				// Group stage draw
				simHistory[homeID] = append(simHistory[homeID], 1)
				simHistory[awayID] = append(simHistory[awayID], 1)
			}

			// Track who reached which round in this simulation
			if isKnockout {
				stageNum := 0
				switch m.Type {
				case "r32":
					stageNum = 1
				case "r16":
					stageNum = 2
				case "qf":
					stageNum = 3
				case "sf":
					stageNum = 4
				case "final":
					stageNum = 5
				}
				if stageNum > 0 {
					setStage(homeID, stageNum)
					setStage(awayID, stageNum)
				}
				if m.Type == "final" {
					setStage(winnerID, 6)
				}
			}
		}

		// Also record group-stage advancements (R32) for this simulation run.
		// Winners, Runners-up, and top 8 3rd-place teams reach R32.
		// We do this by sorting group standings.
		var allThirdPlaces []*GroupStanding
		for _, groupMap := range groupStandings {
			var standings []*GroupStanding
			for _, st := range groupMap {
				standings = append(standings, st)
			}

			// Sort standings of this group
			sort.Slice(standings, func(i, j int) bool {
				if standings[i].Points != standings[j].Points {
					return standings[i].Points > standings[j].Points
				}
				if standings[i].GoalDiff != standings[j].GoalDiff {
					return standings[i].GoalDiff > standings[j].GoalDiff
				}
				if standings[i].GoalsScored != standings[j].GoalsScored {
					return standings[i].GoalsScored > standings[j].GoalsScored
				}
				return standings[i].Elo > standings[j].Elo
			})

			// 1st and 2nd always reach R32
			if len(standings) >= 1 {
				setStage(standings[0].TeamID, 1)
			}
			if len(standings) >= 2 {
				setStage(standings[1].TeamID, 1)
			}
			// 3rd place goes to candidates pool
			if len(standings) >= 3 {
				allThirdPlaces = append(allThirdPlaces, standings[2])
			}
		}

		// Sort 3rd places to find the 8 best
		sort.Slice(allThirdPlaces, func(i, j int) bool {
			if allThirdPlaces[i].Points != allThirdPlaces[j].Points {
				return allThirdPlaces[i].Points > allThirdPlaces[j].Points
			}
			if allThirdPlaces[i].GoalDiff != allThirdPlaces[j].GoalDiff {
				return allThirdPlaces[i].GoalDiff > allThirdPlaces[j].GoalDiff
			}
			if allThirdPlaces[i].GoalsScored != allThirdPlaces[j].GoalsScored {
				return allThirdPlaces[i].GoalsScored > allThirdPlaces[j].GoalsScored
			}
			return allThirdPlaces[i].Elo > allThirdPlaces[j].Elo
		})

		// Top 8 third-place teams reach R32
		for k := 0; k < 8 && k < len(allThirdPlaces); k++ {
			setStage(allThirdPlaces[k].TeamID, 1)
		}

		// Increment counters based on maxStage reached in this simulation iteration
		for tID, stage := range maxStage {
			if stats[tID] != nil {
				if stage >= 1 {
					stats[tID].CountR32++
				}
				if stage >= 2 {
					stats[tID].CountR16++
				}
				if stage >= 3 {
					stats[tID].CountQF++
				}
				if stage >= 4 {
					stats[tID].CountSF++
				}
				if stage >= 5 {
					stats[tID].CountFinal++
				}
				if stage == 6 {
					stats[tID].CountChampion++
				}
			}
		}
	}

	// Compile results
	var results []TeamSimResultsPublic
	for _, st := range stats {
		results = append(results, TeamSimResultsPublic{
			TeamID:       st.TeamID,
			TeamName:     st.TeamName,
			Flag:         st.Flag,
			FifaCode:     st.FifaCode,
			Group:        st.Group,
			ProbR32:      float64(st.CountR32) / float64(iterations),
			ProbR16:      float64(st.CountR16) / float64(iterations),
			ProbQF:       float64(st.CountQF) / float64(iterations),
			ProbSF:       float64(st.CountSF) / float64(iterations),
			ProbFinal:    float64(st.CountFinal) / float64(iterations),
			ProbChampion: float64(st.CountChampion) / float64(iterations),
		})
	}

	// Sort results by Champion probability, then Final, etc.
	sort.Slice(results, func(i, j int) bool {
		if results[i].ProbChampion != results[j].ProbChampion {
			return results[i].ProbChampion > results[j].ProbChampion
		}
		if results[i].ProbFinal != results[j].ProbFinal {
			return results[i].ProbFinal > results[j].ProbFinal
		}
		if results[i].ProbSF != results[j].ProbSF {
			return results[i].ProbSF > results[j].ProbSF
		}
		return results[i].ProbQF > results[j].ProbQF
	})

	return results
}


// Resolves a dynamic team label (e.g. "Winner Group A", "Winner Match 85") to a team ID
func resolveDynamicTeam(label string, winners map[string]string, losers map[string]string,
	groupStandings map[string]map[string]*GroupStanding, teams []Team, r *rand.Rand) string {

	label = strings.TrimSpace(label)
	if label == "" {
		return ""
	}

	// Case 1: Winner of a group (e.g., "Winner Group A")
	if strings.HasPrefix(label, "Winner Group ") {
		groupName := strings.TrimPrefix(label, "Winner Group ")
		standingList := getSortedGroupStandings(groupStandings[groupName])
		if len(standingList) > 0 {
			return standingList[0].TeamID
		}
	}

	// Case 2: Runner-up of a group (e.g., "Runner-up Group H")
	if strings.HasPrefix(label, "Runner-up Group ") {
		groupName := strings.TrimPrefix(label, "Runner-up Group ")
		standingList := getSortedGroupStandings(groupStandings[groupName])
		if len(standingList) > 1 {
			return standingList[1].TeamID
		}
	}

	// Case 3: Winner of a previous match (e.g., "Winner Match 85")
	if strings.HasPrefix(label, "Winner Match ") {
		matchNum := strings.TrimPrefix(label, "Winner Match ")
		return winners[matchNum]
	}

	// Case 4: Loser of a previous match (e.g., "Loser Match 101")
	if strings.HasPrefix(label, "Loser Match ") {
		matchNum := strings.TrimPrefix(label, "Loser Match ")
		return losers[matchNum]
	}

	// Case 5: 3rd Place team, e.g. "3rd Group A/B/C/D/F" or "3rd Group E/F/G/I/J"
	if strings.HasPrefix(label, "3rd Group ") {
		groupsStr := strings.TrimPrefix(label, "3rd Group ")
		groupsAllowed := strings.Split(groupsStr, "/") // e.g. ["A", "B", "C", "D", "F"]

		// Get all 3rd places ranked
		var allThirdPlaces []*GroupStanding
		for _, groupMap := range groupStandings {
			var standings []*GroupStanding
			for _, st := range groupMap {
				standings = append(standings, st)
			}
			sort.Slice(standings, func(i, j int) bool {
				if standings[i].Points != standings[j].Points {
					return standings[i].Points > standings[j].Points
				}
				if standings[i].GoalDiff != standings[j].GoalDiff {
					return standings[i].GoalDiff > standings[j].GoalDiff
				}
				if standings[i].GoalsScored != standings[j].GoalsScored {
					return standings[i].GoalsScored > standings[j].GoalsScored
				}
				return standings[i].Elo > standings[j].Elo
			})
			if len(standings) >= 3 {
				allThirdPlaces = append(allThirdPlaces, standings[2])
			}
		}

		// Sort all 3rd places to get the 8 best
		sort.Slice(allThirdPlaces, func(i, j int) bool {
			if allThirdPlaces[i].Points != allThirdPlaces[j].Points {
				return allThirdPlaces[i].Points > allThirdPlaces[j].Points
			}
			if allThirdPlaces[i].GoalDiff != allThirdPlaces[j].GoalDiff {
				return allThirdPlaces[i].GoalDiff > allThirdPlaces[j].GoalDiff
			}
			if allThirdPlaces[i].GoalsScored != allThirdPlaces[j].GoalsScored {
				return allThirdPlaces[i].GoalsScored > allThirdPlaces[j].GoalsScored
			}
			return allThirdPlaces[i].Elo > allThirdPlaces[j].Elo
		})

		// Select the best 3rd place team that belongs to one of the allowed groups
		// We'll filter the top 8 3rd places by allowed groups
		// Note: since the brackets are set, we look for the first team in the top 8 that matches
		// the allowed groups. To avoid assigning the same team twice in a single simulation run,
		// we can mark them. But since we don't have global state here, we can make a deterministic
		// hash or just take the top-ranked one from the allowed list. Let's take the first one
		// that matches the allowed groups. If none in top 8, we look in the rest.
		
		// Find team by ID in teams to get their group letter
		getTeamGroup := func(teamID string) string {
			for _, t := range teams {
				if t.ID == teamID {
					return t.Group
				}
			}
			return ""
		}

		for _, tp := range allThirdPlaces {
			tpGroup := getTeamGroup(tp.TeamID)
			for _, gAllowed := range groupsAllowed {
				if tpGroup == gAllowed {
					// We return this team ID
					return tp.TeamID
				}
			}
		}
	}

	return ""
}

// Helper to sort a group's standing map
func getSortedGroupStandings(groupMap map[string]*GroupStanding) []*GroupStanding {
	var list []*GroupStanding
	for _, st := range groupMap {
		list = append(list, st)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Points != list[j].Points {
			return list[i].Points > list[j].Points
		}
		if list[i].GoalDiff != list[j].GoalDiff {
			return list[i].GoalDiff > list[j].GoalDiff
		}
		if list[i].GoalsScored != list[j].GoalsScored {
			return list[i].GoalsScored > list[j].GoalsScored
		}
		return list[i].Elo > list[j].Elo
	})
	return list
}
