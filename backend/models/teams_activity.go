package models

import (
	"fmt"
	"sort"
	"time"
)

// DefaultResponderRoleID is the built-in standard team responder role available
// on every Teams activity without manual role setup. Any game module can
// activate it so one player answers for their team across games.
const DefaultResponderRoleID = "team_responder"

type TeamRole struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type TeamRoleAssignment struct {
	TeamID        string    `json:"teamId"`
	RoleID        string    `json:"roleId"`
	ParticipantID string    `json:"participantId"`
	AssignedAt    time.Time `json:"assignedAt"`
}

type TeamsConfig struct {
	SourceModuleID string     `json:"sourceModuleId"`
	Method         string     `json:"method"`
	TeamCount      int        `json:"teamCount"`
	TargetSize     int        `json:"targetSize"`
	Capacity       int        `json:"capacity"`
	Presets        []int      `json:"presets"`
	Roles          []TeamRole `json:"roles,omitempty"`
}

type ActivityTeam struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	Capacity int    `json:"capacity"`
	// Disabled teams stay in the prepared list (name and color preserved)
	// but take no part in distribution, player choice or standings.
	// Zero value means enabled, so stored teams stay enabled after deploy.
	Disabled bool `json:"disabled,omitempty"`
}

type TeamsEntrant struct {
	ParticipantID string `json:"participantId"`
	Name          string `json:"name"`
	TeamID        string `json:"teamId"`
}

type TeamAward struct {
	ID         string    `json:"id"`
	RequestID  string    `json:"requestId"`
	TeamID     string    `json:"teamId"`
	Points     int       `json:"points"`
	Reason     string    `json:"reason"`
	Recipients []string  `json:"recipients"`
	ActorID    string    `json:"actorId"`
	CreatedAt  time.Time `json:"createdAt"`
	ReversesID string    `json:"reversesId,omitempty"`
}

type TeamsPresentationState struct {
	View          string `json:"view"`
	QuestionIndex int    `json:"questionIndex"`
}

type PresentationQuestion struct {
	ID                 string              `json:"id"`
	Type               string              `json:"type"`
	Text               string              `json:"text"`
	Answers            []string            `json:"answers,omitempty"`
	CorrectIndex       int                 `json:"correctIndex"`
	CorrectIndices     []int               `json:"correctIndices,omitempty"`
	CorrectValue       float64             `json:"correctValue,omitempty"`
	RangeConfig        *RangeConfig        `json:"rangeConfig,omitempty"`
	ImageID            *string             `json:"imageId,omitempty"`
	ImageAlt           string              `json:"imageAlt,omitempty"`
	ImageOptions       []ImageOption       `json:"imageOptions,omitempty"`
	WrongPictureConfig *WrongPictureConfig `json:"wrongPictureConfig,omitempty"`
	CorrectNumber      int                 `json:"correctNumber,omitempty"`
	CorrectAnswerText  string              `json:"correctAnswerText,omitempty"`
}

type QuizPresentation struct {
	TemplateID string                 `json:"templateId,omitempty"`
	Title      string                 `json:"title,omitempty"`
	Questions  []PresentationQuestion `json:"questions"`
}

type TeamsActivity struct {
	ID                string                       `json:"id"`
	EventID           string                       `json:"eventId"`
	ModuleID          string                       `json:"moduleId"`
	Name              string                       `json:"name"`
	Status            string                       `json:"status"`
	Revision          int64                        `json:"revision"`
	Config            TeamsConfig                  `json:"config"`
	Teams             []ActivityTeam               `json:"teams"`
	Entrants          []TeamsEntrant               `json:"entrants"`
	SourceMembers     []TeamsEntrant               `json:"sourceMembers"`
	Awards            []TeamAward                  `json:"awards"`
	RoleAssignments   []TeamRoleAssignment         `json:"roleAssignments,omitempty"`
	DefaultResponders map[string]string            `json:"defaultResponders,omitempty"`
	ModuleResponders  map[string]map[string]string `json:"moduleResponders,omitempty"`
	Presentation      *TeamsPresentationState      `json:"presentation,omitempty"`
	CreatedAt         time.Time                    `json:"createdAt"`
	UpdatedAt         time.Time                    `json:"updatedAt"`
	FinishedAt        *time.Time                   `json:"finishedAt,omitempty"`
	Deleted           bool                         `json:"-"`
}

func (a *TeamsActivity) Scores() (map[string]int, map[string]int) {
	teams, people := map[string]int{}, map[string]int{}
	for _, award := range a.Awards {
		teams[award.TeamID] += award.Points
		for _, id := range award.Recipients {
			people[id] += award.Points
		}
	}
	return teams, people
}

func (a *TeamsActivity) ScoreEntries() []ScoreEntry {
	entries := []ScoreEntry{}
	for _, award := range a.Awards {
		base := ScoreEntry{ID: fmt.Sprintf("teams:%s:%s", a.ID, award.ID), EventID: a.EventID, ModuleID: a.ModuleID, Category: ScoreCategoryBase, Points: float64(award.Points), Reason: award.Reason, CreatedAt: award.CreatedAt}
		if award.Points < 0 {
			base.Category = ScoreCategoryPenalty
		}
		if award.ReversesID != "" {
			base.Category = ScoreCategoryAdjustment
		}
		team := base
		team.TeamID = award.TeamID
		entries = append(entries, team)
		for _, id := range award.Recipients {
			person := base
			person.ID += ":" + id
			person.ParticipantID = id
			entries = append(entries, person)
		}
	}
	return entries
}

type TeamsStanding struct {
	ActivityTeam
	Score   int            `json:"score"`
	Rank    int            `json:"rank"`
	Members []TeamsEntrant `json:"members"`
}

func (a *TeamsActivity) Standings() []TeamsStanding {
	totals, _ := a.Scores()
	rows := []TeamsStanding{}
	for _, team := range a.Teams {
		if team.Disabled {
			continue
		}
		row := TeamsStanding{ActivityTeam: team, Score: totals[team.ID], Members: []TeamsEntrant{}}
		for _, member := range a.Entrants {
			if member.TeamID == team.ID {
				row.Members = append(row.Members, member)
			}
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Score == rows[j].Score {
			return rows[i].Name < rows[j].Name
		}
		return rows[i].Score > rows[j].Score
	})
	for i := range rows {
		rows[i].Rank = i + 1
		if i > 0 && rows[i].Score == rows[i-1].Score {
			rows[i].Rank = rows[i-1].Rank
		}
	}
	return rows
}
