package models

import (
	"sort"
	"strings"
	"time"
)

const (
	SupplyHuntProjectorQuiz  = "quiz"
	SupplyHuntProjectorAudit = "audit"
)

type SupplyHuntScoring struct {
	ValidPoints      int  `json:"validPoints"`
	DistortedPenalty int  `json:"distortedPenalty"`
	QuotePenalty     int  `json:"quotePenalty"`
	AllowNegative    bool `json:"allowNegative"`
}

type SupplyHuntRoleRule struct {
	ID           string   `json:"id"`
	FromQuestion int      `json:"fromQuestion"`
	ToQuestion   int      `json:"toQuestion"`
	Roles        []string `json:"roles"`
	Label        string   `json:"label,omitempty"`
}

type SupplyHuntRoleOverride struct {
	Active bool     `json:"active"`
	Roles  []string `json:"roles"`
	Label  string   `json:"label,omitempty"`
}

type SupplyHuntActiveRole struct {
	Roles        []string `json:"roles"`
	Label        string   `json:"label"`
	FromQuestion int      `json:"fromQuestion,omitempty"`
	ToQuestion   int      `json:"toQuestion,omitempty"`
	IsOverride   bool     `json:"isOverride"`
	NextRoles    []string `json:"nextRoles,omitempty"`
	NextLabel    string   `json:"nextLabel,omitempty"`
	NextAt       int      `json:"nextAt,omitempty"`
}

type SupplyHuntScan struct {
	ID           string    `json:"id"`
	TeamID       string    `json:"teamId"`
	Code         string    `json:"code"`
	Category     string    `json:"category"`
	IsValid      bool      `json:"isValid"`
	Reference    string    `json:"reference"`
	Text         string    `json:"text"`
	OriginalText string    `json:"originalText,omitempty"`
	FlawedWord   string    `json:"flawedWord,omitempty"`
	OriginalWord string    `json:"originalWord,omitempty"`
	PrintPage    int       `json:"printPage,omitempty"`
	PrintSlot    string    `json:"printSlot,omitempty"`
	ScannedBy    string    `json:"scannedBy,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	// Recipients snapshots the team's members in team mode at scan time so
	// published points can credit every member, not just the team row.
	Recipients []string `json:"recipients,omitempty"`
}

type SupplyHuntTeam struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

type SupplyHuntTeamSummary struct {
	TeamID         string `json:"teamId"`
	TeamName       string `json:"teamName"`
	TeamColor      string `json:"teamColor,omitempty"`
	TotalCards     int    `json:"totalCards"`
	ValidCount     int    `json:"validCount"`
	DistortedCount int    `json:"distortedCount"`
	QuoteCount     int    `json:"quoteCount"`
	Score          int    `json:"score"`
}

type SupplyHuntState struct {
	Scoring           SupplyHuntScoring       `json:"scoring"`
	RoleSchedule      []SupplyHuntRoleRule    `json:"roleSchedule"`
	RoleOverride      *SupplyHuntRoleOverride `json:"roleOverride,omitempty"`
	ProjectorMode     string                  `json:"projectorMode"`
	RevealSeconds     int                     `json:"revealSeconds,omitempty"`
	Scans             []SupplyHuntScan        `json:"scans"`
	CustomTeams       []SupplyHuntTeam        `json:"customTeams,omitempty"`
	ScoresPublished   bool                    `json:"scoresPublished,omitempty"`
	ScoresPublishedAt *time.Time              `json:"scoresPublishedAt,omitempty"`
}

func formatRoleLabel(label string, roles []string) string {
	if trimmed := strings.TrimSpace(label); trimmed != "" {
		return trimmed
	}
	return strings.Join(roles, " и ")
}

func (s *SupplyHuntState) ResolveActiveRole(questionIndex int) *SupplyHuntActiveRole {
	if s == nil {
		return nil
	}
	if s.RoleOverride != nil && s.RoleOverride.Active && (len(s.RoleOverride.Roles) > 0 || strings.TrimSpace(s.RoleOverride.Label) != "") {
		roles := append([]string(nil), s.RoleOverride.Roles...)
		return &SupplyHuntActiveRole{
			Roles:      roles,
			Label:      formatRoleLabel(s.RoleOverride.Label, roles),
			IsOverride: true,
		}
	}
	if len(s.RoleSchedule) == 0 {
		return nil
	}
	qNum := questionIndex + 1
	if qNum < 1 {
		qNum = 1
	}
	for i, rule := range s.RoleSchedule {
		if qNum >= rule.FromQuestion && (rule.ToQuestion == 0 || qNum <= rule.ToQuestion) {
			roles := append([]string(nil), rule.Roles...)
			res := &SupplyHuntActiveRole{
				Roles:        roles,
				Label:        formatRoleLabel(rule.Label, roles),
				FromQuestion: rule.FromQuestion,
				ToQuestion:   rule.ToQuestion,
				IsOverride:   false,
			}
			if i+1 < len(s.RoleSchedule) {
				next := s.RoleSchedule[i+1]
				res.NextRoles = append([]string(nil), next.Roles...)
				res.NextLabel = formatRoleLabel(next.Label, next.Roles)
				res.NextAt = next.FromQuestion
			}
			return res
		}
	}
	return &SupplyHuntActiveRole{
		Roles: []string{"Все должности"},
		Label: "Все должности",
	}
}

func (s *SupplyHuntState) ComputeSummaries(teams []SupplyHuntTeam) []SupplyHuntTeamSummary {
	byID := make(map[string]*SupplyHuntTeamSummary, len(teams))
	order := make([]string, 0, len(teams))
	for _, t := range teams {
		if t.ID == "" {
			continue
		}
		if _, exists := byID[t.ID]; exists {
			continue
		}
		byID[t.ID] = &SupplyHuntTeamSummary{
			TeamID:    t.ID,
			TeamName:  t.Name,
			TeamColor: t.Color,
		}
		order = append(order, t.ID)
	}
	if s != nil {
		for _, scan := range s.Scans {
			row, ok := byID[scan.TeamID]
			if !ok {
				row = &SupplyHuntTeamSummary{
					TeamID:   scan.TeamID,
					TeamName: scan.TeamID,
				}
				byID[scan.TeamID] = row
				order = append(order, scan.TeamID)
			}
			row.TotalCards++
			switch {
			case scan.IsValid || scan.Category == "true":
				row.ValidCount++
			case scan.Category == "distorted" || scan.Category == "distorted_hard":
				row.DistortedCount++
			default:
				row.QuoteCount++
			}
		}
	}
	scoring := SupplyHuntScoring{ValidPoints: 20, DistortedPenalty: 1, QuotePenalty: 0}
	if s != nil {
		scoring = s.Scoring
	}
	out := make([]SupplyHuntTeamSummary, 0, len(order))
	for _, id := range order {
		row := byID[id]
		score := row.ValidCount*scoring.ValidPoints - row.DistortedCount*scoring.DistortedPenalty - row.QuoteCount*scoring.QuotePenalty
		if !scoring.AllowNegative && score < 0 {
			score = 0
		}
		row.Score = score
		out = append(out, *row)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].ValidCount != out[j].ValidCount {
			return out[i].ValidCount > out[j].ValidCount
		}
		return out[i].TeamName < out[j].TeamName
	})
	return out
}
