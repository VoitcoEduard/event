package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

// TeamModeConfig lives in module.data["teamMode"] for game modules (quiz,
// wrong_pictures, simple_quiz, supply_hunt). When enabled, only the current
// holder of RoleID in the source Teams activity may answer for their team,
// and earned points are credited to the team and to every member snapshot.
type TeamModeConfig struct {
	SourceModuleID string `json:"sourceModuleId"`
	RoleID         string `json:"roleId"`
}

func (c TeamModeConfig) Enabled() bool {
	return strings.TrimSpace(c.SourceModuleID) != ""
}

func ParseTeamMode(data map[string]any) (TeamModeConfig, bool) {
	if data == nil {
		return TeamModeConfig{}, false
	}
	raw, ok := data["teamMode"]
	if !ok || raw == nil {
		return TeamModeConfig{}, false
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return TeamModeConfig{}, false
	}
	var cfg TeamModeConfig
	if err := json.Unmarshal(encoded, &cfg); err != nil {
		return TeamModeConfig{}, false
	}
	cfg.SourceModuleID = strings.TrimSpace(cfg.SourceModuleID)
	cfg.RoleID = strings.TrimSpace(cfg.RoleID)
	return cfg, cfg.Enabled()
}

// ValidateTeamMode checks the config against the event's module order: the
// source must be an earlier Teams module. When RoleID is empty, the module
// uses its own per-module responder slot (no pre-created Teams roles needed).
// When RoleID is set, it must match a role defined on the source Teams module.
func ValidateTeamMode(event *models.Event, moduleID string, cfg TeamModeConfig) error {
	return ValidateTeamModeWithRoles(event, moduleID, cfg, nil)
}

// ValidateTeamModeWithRoles validates team mode and accepts roles saved either
// in module.Data["teamsConfig"] or live on the source TeamsActivity.
func ValidateTeamModeWithRoles(event *models.Event, moduleID string, cfg TeamModeConfig, extraRoles []models.TeamRole) error {
	if !cfg.Enabled() {
		return nil
	}
	if event == nil {
		return teamsError("Team mode source module not found in this event")
	}
	sourceIndex, currentIndex := -1, -1
	var source *models.Module
	for i := range event.Modules {
		if event.Modules[i].ID == moduleID {
			currentIndex = i
		}
		if event.Modules[i].ID == cfg.SourceModuleID {
			sourceIndex = i
			source = &event.Modules[i]
		}
	}
	if source == nil || source.Type != models.ModuleTypeTeams || sourceIndex < 0 || (currentIndex >= 0 && sourceIndex >= currentIndex) {
		return teamsError("Team mode source must be an earlier Teams module in this event")
	}
	if cfg.RoleID == "" || cfg.RoleID == models.DefaultResponderRoleID {
		return nil
	}
	roles := teamsRolesFromModuleData(source)
	for _, role := range roles {
		if role.ID == cfg.RoleID {
			return nil
		}
	}
	for _, role := range extraRoles {
		if role.ID == cfg.RoleID {
			return nil
		}
	}
	if len(roles) == 0 && len(extraRoles) == 0 {
		return teamsError("The source Teams module has no roles; add an answering role there first")
	}
	return teamsError("Team mode role is not defined in the source Teams module")
}

func teamsRolesFromModuleData(module *models.Module) []models.TeamRole {
	if module == nil {
		return nil
	}
	raw, ok := module.Data["teamsConfig"]
	if !ok || raw == nil {
		return nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var cfg models.TeamsConfig
	if err := json.Unmarshal(encoded, &cfg); err != nil {
		return nil
	}
	return cfg.Roles
}

// TeamAnswerRights resolves one participant against a source Teams activity.
type TeamAnswerRights struct {
	TeamID          string
	TeamName        string
	TeamColor       string
	ParticipantName string
	MemberIDs       []string
	IsResponder     bool
	ResponderID     string
	ResponderName   string
}

// ResolveTeamAnswerRights returns the participant's team rights in the
// activity using a Teams-level roleID. ok=false means the participant is not an
// assigned entrant of the activity (unknown participant, or entrant without a team).
func ResolveTeamAnswerRights(a *models.TeamsActivity, participantID, roleID string) (TeamAnswerRights, bool) {
	return ResolveTeamAnswerRightsForModule(a, "", participantID, roleID)
}

// ResolveTeamAnswerRightsForModule returns the participant's team rights for a
// specific game module. When roleID is non-empty, it checks Teams-level
// RoleAssignments; when roleID is empty, it checks ModuleResponders[moduleID].
func ResolveTeamAnswerRightsForModule(a *models.TeamsActivity, moduleID, participantID, roleID string) (TeamAnswerRights, bool) {
	if a == nil || participantID == "" {
		return TeamAnswerRights{}, false
	}
	teamID := ""
	participantName := ""
	for _, entrant := range a.Entrants {
		if entrant.ParticipantID == participantID && entrant.TeamID != "" {
			teamID = entrant.TeamID
			participantName = entrant.Name
			break
		}
	}
	idx := TeamIndex(a, teamID)
	if teamID == "" || idx < 0 || a.Teams[idx].Disabled {
		return TeamAnswerRights{}, false
	}
	team := a.Teams[idx]
	rights := TeamAnswerRights{TeamID: team.ID, TeamName: team.Name, TeamColor: team.Color, ParticipantName: participantName}
	entrantName := make(map[string]string)
	for _, entrant := range a.Entrants {
		if entrant.TeamID == teamID {
			rights.MemberIDs = append(rights.MemberIDs, entrant.ParticipantID)
			entrantName[entrant.ParticipantID] = entrant.Name
		}
	}
	roleID = strings.TrimSpace(roleID)
	moduleID = strings.TrimSpace(moduleID)
	if roleID == models.DefaultResponderRoleID {
		if a.DefaultResponders != nil {
			if pid := a.DefaultResponders[teamID]; pid != "" {
				if name, inTeam := entrantName[pid]; inTeam {
					rights.ResponderID = pid
					rights.ResponderName = name
				}
			}
		}
	} else if roleID != "" {
		for _, ra := range a.RoleAssignments {
			if ra.TeamID != teamID || ra.RoleID != roleID {
				continue
			}
			if name, inTeam := entrantName[ra.ParticipantID]; inTeam {
				rights.ResponderID = ra.ParticipantID
				rights.ResponderName = name
			}
		}
	} else if moduleID != "" && a.ModuleResponders != nil {
		if pid := a.ModuleResponders[moduleID][teamID]; pid != "" {
			if name, inTeam := entrantName[pid]; inTeam {
				rights.ResponderID = pid
				rights.ResponderName = name
			}
		}
	}
	rights.IsResponder = rights.ResponderID != "" && rights.ResponderID == participantID
	return rights, true
}

// TeamAnswerEntries builds the score entries for one team answer: one entry
// for the team plus one per member (recipients snapshot), mirroring
// TeamsActivity.ScoreEntries semantics.
func TeamAnswerEntries(eventID, moduleID, baseID, teamID string, points int, recipients []string, reason string, at time.Time) []models.ScoreEntry {
	category := models.ScoreCategoryBase
	if points < 0 {
		category = models.ScoreCategoryPenalty
	}
	base := models.ScoreEntry{ID: baseID, EventID: eventID, ModuleID: moduleID, Category: category, Points: float64(points), Reason: reason, CreatedAt: at}
	team := base
	team.TeamID = teamID
	entries := []models.ScoreEntry{team}
	seen := map[string]bool{}
	for _, id := range recipients {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		person := base
		person.ID = fmt.Sprintf("%s:%s", baseID, id)
		person.ParticipantID = id
		entries = append(entries, person)
	}
	return entries
}
