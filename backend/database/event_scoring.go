package database

import (
	"context"
	"encoding/json"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
)

type EventScores struct {
	Games        []models.QuizResult     `json:"games"`
	Entries      []models.ScoreEntry     `json:"entries"`
	Teams        []EventScoreTeam        `json:"teams"`
	Participants []EventScoreParticipant `json:"participants"`
}

type EventScoreTeam struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ModuleID string `json:"moduleId"`
}
type EventScoreParticipant struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	TeamID      string `json:"teamId,omitempty"`
	TeamName    string `json:"teamName,omitempty"`
	TeamColor   string `json:"teamColor,omitempty"`
}

func LoadEventScores(ctx context.Context, db *postgres.Store, eventID string) (*EventScores, error) {
	event, err := db.GetEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}
	modules := map[string]bool{}
	for _, m := range event.Modules {
		modules[m.ID] = true
	}
	games, err := db.LatestQuizResults(ctx, eventID)
	if err != nil {
		return nil, err
	}
	simpleGames, err := db.PublishedSimpleQuizResults(ctx, eventID)
	if err != nil {
		return nil, err
	}
	games = append(games, simpleGames...)
	entries, err := db.ScoreEntries(ctx, eventID)
	if err != nil {
		return nil, err
	}
	activities, err := db.TeamsActivities(ctx, eventID)
	if err != nil {
		return nil, err
	}
	out := &EventScores{Games: games, Entries: []models.ScoreEntry{}, Teams: []EventScoreTeam{}, Participants: []EventScoreParticipant{}}
	for _, entry := range entries {
		if modules[entry.ModuleID] {
			out.Entries = append(out.Entries, entry)
		}
	}
	seenTeams := map[string]bool{}
	activityByModule := make(map[string]models.TeamsActivity, len(activities))
	for _, a := range activities {
		activityByModule[a.ModuleID] = a
	}
	for _, m := range event.Modules {
		a, ok := activityByModule[m.ID]
		if !ok {
			continue
		}
		out.Entries = append(out.Entries, a.ScoreEntries()...)
		teamInfo := make(map[string]models.ActivityTeam, len(a.Teams))
		for _, team := range a.Teams {
			teamInfo[team.ID] = team
			seenTeams[team.ID] = true
			out.Teams = append(out.Teams, EventScoreTeam{team.ID, team.Name, a.ModuleID})
		}
		for _, person := range a.Entrants {
			ep := EventScoreParticipant{ID: person.ParticipantID, DisplayName: person.Name}
			if team, ok := teamInfo[person.TeamID]; ok && !team.Disabled {
				ep.TeamID = team.ID
				ep.TeamName = team.Name
				ep.TeamColor = team.Color
			}
			out.Participants = append(out.Participants, ep)
		}
	}
	for _, m := range event.Modules {
		if m.Type != models.ModuleTypeSupplyHunt || m.Data == nil {
			continue
		}
		rawSH, ok := m.Data["supplyHunt"]
		if !ok || rawSH == nil {
			continue
		}
		b, err := json.Marshal(rawSH)
		if err != nil {
			continue
		}
		var sh models.SupplyHuntState
		if err := json.Unmarshal(b, &sh); err != nil {
			continue
		}
		for _, team := range sh.CustomTeams {
			if team.ID == "" || team.Name == "" || seenTeams[team.ID] {
				continue
			}
			seenTeams[team.ID] = true
			out.Teams = append(out.Teams, EventScoreTeam{team.ID, team.Name, m.ID})
		}
	}
	return out, nil
}

func (s *EventScores) PlayerTotal(playerID string) float64 {
	total := 0.0
	for _, game := range s.Games {
		for _, player := range game.Players {
			if player.ID == playerID {
				total += float64(player.Score)
			}
		}
	}
	for _, entry := range s.Entries {
		if entry.ParticipantID == playerID {
			total += entry.Points
		}
	}
	return total
}
