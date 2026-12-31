package services

import (
	"slices"

	"github.com/user/go-expo-sample/backend/models"
)

// ParticipantTeamStatus is the public, PII-minimal projection of a participant's
// current team resolved across an event's Teams modules.
type ParticipantTeamStatus struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Color         string   `json:"color"`
	Score         float64  `json:"score"`
	ModuleID      string   `json:"moduleId"`
	ModuleName    string   `json:"moduleName"`
	ModuleActive  bool     `json:"moduleActive"`
	Members       []string `json:"members"`
	MemberRoles   []string `json:"memberRoles,omitempty"`
	MyMemberIndex *int     `json:"myMemberIndex,omitempty"`
}

// EventTeamEntry stores an immutable team projection and each member's index in Members
// so concurrent readers never mutate shared state.
type EventTeamEntry struct {
	Status      ParticipantTeamStatus
	MemberIndex int
}

// EventTeamSnapshot maps participant IDs to their resolved team entry for an event.
type EventTeamSnapshot struct {
	ByParticipant map[string]EventTeamEntry
}

// Resolve returns a per-participant copy of the resolved team status, or nil when unassigned.
func (s *EventTeamSnapshot) Resolve(participantID string) *ParticipantTeamStatus {
	if s == nil || participantID == "" {
		return nil
	}
	entry, ok := s.ByParticipant[participantID]
	if !ok {
		return nil
	}
	out := entry.Status
	if entry.MemberIndex >= 0 && entry.MemberIndex < len(out.Members) {
		idx := entry.MemberIndex
		out.MyMemberIndex = &idx
	}
	return &out
}

// EventHasTeamsModule reports whether the event contains at least one Teams module.
func EventHasTeamsModule(event *models.Event) bool {
	if event == nil {
		return false
	}
	for _, mod := range event.Modules {
		if mod.Type == models.ModuleTypeTeams {
			return true
		}
	}
	return false
}

// BuildEventTeamSnapshot resolves each participant's current team across an event's
// existing Teams modules.
//
// Selection order (following event.Modules order, last matching module wins):
//  1. Active Teams module (module.IsActive and activity status "setup" or "live") where the
//     participant has a non-empty teamId referring to an existing team.
//  2. Fallback to the last Teams module of any status where the participant has a valid teamId.
//
// Team score sums all award points with the same team ID across non-deleted Teams activities
// belonging to existing modules plus manual score entries for that team ID across existing modules.
func BuildEventTeamSnapshot(event *models.Event, activities []models.TeamsActivity, teamEntries []models.ScoreEntry) *EventTeamSnapshot {
	snapshot := &EventTeamSnapshot{ByParticipant: map[string]EventTeamEntry{}}
	if event == nil || len(event.Modules) == 0 || len(activities) == 0 {
		return snapshot
	}

	moduleExists := make(map[string]bool, len(event.Modules))
	teamsModules := make(map[string]bool)
	for _, mod := range event.Modules {
		moduleExists[mod.ID] = true
		if mod.Type == models.ModuleTypeTeams {
			teamsModules[mod.ID] = true
		}
	}
	if len(teamsModules) == 0 {
		return snapshot
	}

	activityByModule := make(map[string]*models.TeamsActivity, len(activities))
	teamTotals := make(map[string]float64)
	for i := range activities {
		act := &activities[i]
		if act.Deleted || !teamsModules[act.ModuleID] {
			continue
		}
		activityByModule[act.ModuleID] = act
		for _, award := range act.Awards {
			teamTotals[award.TeamID] += float64(award.Points)
		}
	}
	for _, entry := range teamEntries {
		if entry.TeamID == "" || !moduleExists[entry.ModuleID] {
			continue
		}
		teamTotals[entry.TeamID] += entry.Points
	}

	activePick := make(map[string]EventTeamEntry)
	fallbackPick := make(map[string]EventTeamEntry)

	for _, mod := range event.Modules {
		if mod.Type != models.ModuleTypeTeams {
			continue
		}
		act := activityByModule[mod.ID]
		if act == nil || len(act.Teams) == 0 || len(act.Entrants) == 0 {
			continue
		}
		moduleActive := mod.IsActive && (act.Status == "setup" || act.Status == "live")
		moduleName := mod.Name
		if moduleName == "" {
			moduleName = act.Name
		}

		roleNames := make(map[string]string, len(act.Config.Roles))
		for _, role := range act.Config.Roles {
			roleNames[role.ID] = role.Name
		}
		memberRoleByParticipant := make(map[string]string, len(act.RoleAssignments))
		for _, ra := range act.RoleAssignments {
			if roleName := roleNames[ra.RoleID]; roleName != "" {
				memberRoleByParticipant[ra.ParticipantID] = roleName
			}
		}

		// Group entrants by valid teamId while preserving entrant ordering.
		teamMembers := make(map[string][]string, len(act.Teams))
		teamMemberIDs := make(map[string][]string, len(act.Teams))
		for _, entrant := range act.Entrants {
			if entrant.ParticipantID == "" || entrant.TeamID == "" {
				continue
			}
			if TeamIndex(act, entrant.TeamID) < 0 {
				continue
			}
			teamMembers[entrant.TeamID] = append(teamMembers[entrant.TeamID], entrant.Name)
			teamMemberIDs[entrant.TeamID] = append(teamMemberIDs[entrant.TeamID], entrant.ParticipantID)
		}

		for _, team := range act.Teams {
			memberIDs := teamMemberIDs[team.ID]
			if len(memberIDs) == 0 {
				continue
			}
			var memberRoles []string
			if len(act.Config.Roles) > 0 {
				memberRoles = make([]string, len(memberIDs))
				for idx, participantID := range memberIDs {
					memberRoles[idx] = memberRoleByParticipant[participantID]
				}
			}
			base := ParticipantTeamStatus{
				ID:           team.ID,
				Name:         team.Name,
				Color:        team.Color,
				Score:        teamTotals[team.ID],
				ModuleID:     mod.ID,
				ModuleName:   moduleName,
				ModuleActive: moduleActive,
				Members:      slices.Clip(teamMembers[team.ID]),
				MemberRoles:  memberRoles,
			}
			for idx, participantID := range memberIDs {
				entry := EventTeamEntry{Status: base, MemberIndex: idx}
				fallbackPick[participantID] = entry
				if moduleActive {
					activePick[participantID] = entry
				}
			}
		}
	}

	for participantID, entry := range fallbackPick {
		snapshot.ByParticipant[participantID] = entry
	}
	for participantID, entry := range activePick {
		snapshot.ByParticipant[participantID] = entry
	}
	return snapshot
}
