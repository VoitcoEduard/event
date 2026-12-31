package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/utils"
)

var ErrTeamsConflict = errors.New("activity changed; refresh and try again")

type TeamsError struct{ Message string }

func (e *TeamsError) Error() string   { return e.Message }
func teamsError(message string) error { return &TeamsError{message} }

type TeamsActivityStore interface {
	Get(context.Context, string, string) (*models.TeamsActivity, error)
	Create(context.Context, *models.TeamsActivity) error
	CompareAndSwap(context.Context, *models.TeamsActivity, int64) (bool, error)
}
type TeamsActivityService struct{ Store TeamsActivityStore }

func (s *TeamsActivityService) Mutate(ctx context.Context, eventID, moduleID string, fn func(*models.TeamsActivity) error) (*models.TeamsActivity, error) {
	for attempt := 0; attempt < 24; attempt++ {
		if attempt > 0 {
			delay := time.Duration(2+rand.IntN(min(40, attempt*4+4))) * time.Millisecond
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}
		a, err := s.Store.Get(ctx, eventID, moduleID)
		if err != nil {
			return nil, err
		}
		revision := a.Revision
		if err = fn(a); err != nil {
			return nil, err
		}
		a.Revision++
		a.UpdatedAt = time.Now()
		ok, err := s.Store.CompareAndSwap(ctx, a, revision)
		if err != nil {
			return nil, err
		}
		if ok {
			return a, nil
		}
	}
	return nil, ErrTeamsConflict
}

func ValidateTeamsConfig(c *models.TeamsConfig) error {
	if c.Method == "" {
		c.Method = "random"
	}
	if c.Method != "random" && c.Method != "choice" && c.Method != "manual" {
		return teamsError("Choose random, choice or manual formation")
	}
	if c.TeamCount < 0 || c.TargetSize < 0 || c.Capacity < 0 || c.TeamCount > 200 {
		return teamsError("Invalid team count, size or capacity")
	}
	if c.TeamCount > 0 && c.TargetSize > 0 {
		return teamsError("Choose either a team count or a target size")
	}
	if len(c.Presets) == 0 {
		c.Presets = []int{1, 5, 10}
	}
	if len(c.Presets) > 12 {
		return teamsError("Use at most 12 award presets")
	}
	for _, p := range c.Presets {
		if p == 0 || p > 1000000 || p < -1000000 {
			return teamsError("Award presets must be nonzero whole numbers up to 1000000")
		}
	}
	roles, err := ValidateTeamRoles(c.Roles)
	if err != nil {
		return err
	}
	c.Roles = roles
	return nil
}

func ValidateTeamRoles(roles []models.TeamRole) ([]models.TeamRole, error) {
	if len(roles) == 0 {
		return []models.TeamRole{}, nil
	}
	if len(roles) > 20 {
		return nil, teamsError("Use at most 20 team roles")
	}
	out := make([]models.TeamRole, 0, len(roles))
	seenIDs := make(map[string]bool, len(roles))
	seenNames := make(map[string]bool, len(roles))
	for _, r := range roles {
		r.ID = strings.TrimSpace(r.ID)
		r.Name = strings.TrimSpace(r.Name)
		r.Description = strings.TrimSpace(r.Description)
		if r.Name == "" || len(r.Name) > 80 {
			return nil, teamsError("Each role needs a name up to 80 characters")
		}
		if len(r.Description) > 400 {
			return nil, teamsError("Role description must be at most 400 characters")
		}
		if r.ID == "" {
			r.ID = utils.NewID()
		}
		if r.ID == models.DefaultResponderRoleID {
			return nil, teamsError("Role ID is reserved for the default team responder")
		}
		if len(r.ID) > 120 {
			return nil, teamsError("Role ID is too long")
		}
		if seenIDs[r.ID] {
			return nil, teamsError("Role IDs must be unique")
		}
		nameKey := strings.ToLower(r.Name)
		if seenNames[nameKey] {
			return nil, teamsError("Role names must be unique")
		}
		seenIDs[r.ID] = true
		seenNames[nameKey] = true
		out = append(out, r)
	}
	return out, nil
}

func NewTeamsActivity(eventID, moduleID, name string, c models.TeamsConfig) *models.TeamsActivity {
	return &models.TeamsActivity{ID: utils.NewID(), EventID: eventID, ModuleID: moduleID, Name: name, Status: "setup", Revision: 1, Config: c, Teams: []models.ActivityTeam{}, Entrants: []models.TeamsEntrant{}, SourceMembers: []models.TeamsEntrant{}, Awards: []models.TeamAward{}, RoleAssignments: []models.TeamRoleAssignment{}, CreatedAt: time.Now(), UpdatedAt: time.Now()}
}
func RoleIndex(a *models.TeamsActivity, id string) int {
	return slices.IndexFunc(a.Config.Roles, func(r models.TeamRole) bool { return r.ID == id })
}
func PruneRoleAssignments(a *models.TeamsActivity) {
	teamByParticipant := make(map[string]string, len(a.Entrants))
	for _, p := range a.Entrants {
		teamByParticipant[p.ParticipantID] = p.TeamID
	}
	if len(a.RoleAssignments) > 0 {
		kept := a.RoleAssignments[:0]
		for _, ra := range a.RoleAssignments {
			idx := TeamIndex(a, ra.TeamID)
			if idx < 0 || a.Teams[idx].Disabled || RoleIndex(a, ra.RoleID) < 0 {
				continue
			}
			if teamByParticipant[ra.ParticipantID] != ra.TeamID {
				continue
			}
			kept = append(kept, ra)
		}
		a.RoleAssignments = kept
	}
	for teamID, pid := range a.DefaultResponders {
		idx := TeamIndex(a, teamID)
		if idx < 0 || a.Teams[idx].Disabled || teamByParticipant[pid] != teamID {
			delete(a.DefaultResponders, teamID)
		}
	}
	for modID, byTeam := range a.ModuleResponders {
		for teamID, pid := range byTeam {
			idx := TeamIndex(a, teamID)
			if idx < 0 || a.Teams[idx].Disabled || teamByParticipant[pid] != teamID {
				delete(byTeam, teamID)
			}
		}
		if len(byTeam) == 0 {
			delete(a.ModuleResponders, modID)
		}
	}
}
func SaveTeamsRoles(a *models.TeamsActivity, roles []models.TeamRole) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	validated, err := ValidateTeamRoles(roles)
	if err != nil {
		return err
	}
	a.Config.Roles = validated
	PruneRoleAssignments(a)
	return nil
}
func ClaimTeamRole(a *models.TeamsActivity, participantID, roleID string) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	i := entrantIndex(a, participantID)
	if i < 0 {
		return teamsError("Enter the activity first")
	}
	teamID := a.Entrants[i].TeamID
	idx := TeamIndex(a, teamID)
	if teamID == "" || idx < 0 || a.Teams[idx].Disabled {
		return teamsError("Join a team before claiming a role")
	}
	if RoleIndex(a, roleID) < 0 {
		return teamsError("Role not found in this activity")
	}
	for _, ra := range a.RoleAssignments {
		if ra.TeamID == teamID && ra.RoleID == roleID && ra.ParticipantID == participantID {
			return nil
		}
	}
	filtered := make([]models.TeamRoleAssignment, 0, len(a.RoleAssignments)+1)
	for _, ra := range a.RoleAssignments {
		if ra.ParticipantID == participantID {
			continue
		}
		if ra.TeamID == teamID && ra.RoleID == roleID {
			continue
		}
		filtered = append(filtered, ra)
	}
	filtered = append(filtered, models.TeamRoleAssignment{
		TeamID:        teamID,
		RoleID:        roleID,
		ParticipantID: participantID,
		AssignedAt:    time.Now().UTC(),
	})
	a.RoleAssignments = filtered
	return nil
}
func ReleaseTeamRole(a *models.TeamsActivity, participantID, roleID string) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	if entrantIndex(a, participantID) < 0 {
		return teamsError("Enter the activity first")
	}
	if len(a.RoleAssignments) == 0 {
		return nil
	}
	filtered := make([]models.TeamRoleAssignment, 0, len(a.RoleAssignments))
	for _, ra := range a.RoleAssignments {
		if ra.ParticipantID == participantID && (roleID == "" || ra.RoleID == roleID) {
			continue
		}
		filtered = append(filtered, ra)
	}
	a.RoleAssignments = filtered
	return nil
}

// ClaimDefaultResponder assigns participantID as their team's standard
// responder (DefaultResponderRoleID), shared across game modules that activate
// the default role. Works even when the Teams activity has no custom roles or
// has already completed.
func ClaimDefaultResponder(a *models.TeamsActivity, participantID string) error {
	if a.Deleted {
		return teamsError("Teams activity is no longer available")
	}
	i := entrantIndex(a, participantID)
	if i < 0 {
		return teamsError("Enter the activity first")
	}
	teamID := a.Entrants[i].TeamID
	idx := TeamIndex(a, teamID)
	if teamID == "" || idx < 0 || a.Teams[idx].Disabled {
		return teamsError("Join a team before claiming a role")
	}
	if a.DefaultResponders == nil {
		a.DefaultResponders = make(map[string]string)
	}
	a.DefaultResponders[teamID] = participantID
	return nil
}

// ReleaseDefaultResponder frees the caller's standard responder slot for their team.
func ReleaseDefaultResponder(a *models.TeamsActivity, participantID string) error {
	if a.Deleted {
		return teamsError("Teams activity is no longer available")
	}
	i := entrantIndex(a, participantID)
	if i < 0 {
		return teamsError("Enter the activity first")
	}
	teamID := a.Entrants[i].TeamID
	if teamID == "" || a.DefaultResponders == nil {
		return nil
	}
	if a.DefaultResponders[teamID] == participantID {
		delete(a.DefaultResponders, teamID)
	}
	return nil
}

// ClaimModuleResponder assigns participantID as their team's responder for a
// specific downstream game module (targetModuleID). Unlike Teams-level roles,
// this does not require pre-configured roles on the Teams activity and works
// even after the Teams activity has been completed.
func ClaimModuleResponder(a *models.TeamsActivity, targetModuleID, participantID string) error {
	if a.Deleted {
		return teamsError("Teams activity is no longer available")
	}
	targetModuleID = strings.TrimSpace(targetModuleID)
	if targetModuleID == "" || len(targetModuleID) > 120 {
		return teamsError("Target module is required")
	}
	i := entrantIndex(a, participantID)
	if i < 0 {
		return teamsError("Enter the activity first")
	}
	teamID := a.Entrants[i].TeamID
	idx := TeamIndex(a, teamID)
	if teamID == "" || idx < 0 || a.Teams[idx].Disabled {
		return teamsError("Join a team before claiming a role")
	}
	if a.ModuleResponders == nil {
		a.ModuleResponders = make(map[string]map[string]string)
	}
	if a.ModuleResponders[targetModuleID] == nil {
		a.ModuleResponders[targetModuleID] = make(map[string]string)
	}
	a.ModuleResponders[targetModuleID][teamID] = participantID
	return nil
}

// ReleaseModuleResponder frees the caller's responder slot for targetModuleID.
func ReleaseModuleResponder(a *models.TeamsActivity, targetModuleID, participantID string) error {
	if a.Deleted {
		return teamsError("Teams activity is no longer available")
	}
	targetModuleID = strings.TrimSpace(targetModuleID)
	if targetModuleID == "" || len(targetModuleID) > 120 {
		return teamsError("Target module is required")
	}
	i := entrantIndex(a, participantID)
	if i < 0 {
		return teamsError("Enter the activity first")
	}
	teamID := a.Entrants[i].TeamID
	if teamID == "" || a.ModuleResponders == nil {
		return nil
	}
	byTeam := a.ModuleResponders[targetModuleID]
	if byTeam == nil {
		return nil
	}
	if byTeam[teamID] == participantID {
		delete(byTeam, teamID)
		if len(byTeam) == 0 {
			delete(a.ModuleResponders, targetModuleID)
		}
	}
	return nil
}
func AdminAssignTeamRole(a *models.TeamsActivity, teamID, roleID, participantID string) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	idx := TeamIndex(a, teamID)
	if idx < 0 {
		return teamsError("Team not found in this activity")
	}
	if a.Teams[idx].Disabled {
		return teamsError("This team is turned off")
	}
	if participantID != "" {
		i := entrantIndex(a, participantID)
		if i < 0 || a.Entrants[i].TeamID != teamID {
			return teamsError("Participant is not in this team")
		}
	}
	if roleID == models.DefaultResponderRoleID {
		if participantID == "" {
			delete(a.DefaultResponders, teamID)
			return nil
		}
		if a.DefaultResponders == nil {
			a.DefaultResponders = make(map[string]string)
		}
		a.DefaultResponders[teamID] = participantID
		return nil
	}
	if RoleIndex(a, roleID) < 0 {
		return teamsError("Role not found in this activity")
	}
	filtered := make([]models.TeamRoleAssignment, 0, len(a.RoleAssignments)+1)
	for _, ra := range a.RoleAssignments {
		if ra.TeamID == teamID && ra.RoleID == roleID {
			continue
		}
		if participantID != "" && ra.ParticipantID == participantID {
			continue
		}
		filtered = append(filtered, ra)
	}
	if participantID != "" {
		filtered = append(filtered, models.TeamRoleAssignment{
			TeamID:        teamID,
			RoleID:        roleID,
			ParticipantID: participantID,
			AssignedAt:    time.Now().UTC(),
		})
	}
	a.RoleAssignments = filtered
	return nil
}
func ResetTeamRoles(a *models.TeamsActivity, teamID string) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	if teamID == "" {
		a.RoleAssignments = []models.TeamRoleAssignment{}
		a.DefaultResponders = nil
		return nil
	}
	if TeamIndex(a, teamID) < 0 {
		return teamsError("Team not found in this activity")
	}
	delete(a.DefaultResponders, teamID)
	filtered := make([]models.TeamRoleAssignment, 0, len(a.RoleAssignments))
	for _, ra := range a.RoleAssignments {
		if ra.TeamID == teamID {
			continue
		}
		filtered = append(filtered, ra)
	}
	a.RoleAssignments = filtered
	return nil
}
func TeamIndex(a *models.TeamsActivity, id string) int {
	return slices.IndexFunc(a.Teams, func(t models.ActivityTeam) bool { return t.ID == id })
}
func entrantIndex(a *models.TeamsActivity, id string) int {
	return slices.IndexFunc(a.Entrants, func(p models.TeamsEntrant) bool { return p.ParticipantID == id })
}
func ensureEditable(a *models.TeamsActivity) error {
	if a.Status == "completed" {
		return teamsError("Reopen the activity before making changes")
	}
	return nil
}
func AddTeamsEntrant(a *models.TeamsActivity, p models.TeamsEntrant) error {
	if i := entrantIndex(a, p.ParticipantID); i >= 0 {
		a.Entrants[i].Name = p.Name
		return nil
	}
	if err := ensureEditable(a); err != nil {
		return err
	}
	p.TeamID = ""
	for _, source := range a.SourceMembers {
		if source.ParticipantID != p.ParticipantID {
			continue
		}
		if idx := TeamIndex(a, source.TeamID); idx >= 0 && !a.Teams[idx].Disabled {
			p.TeamID = source.TeamID
		}
		break
	}
	a.Entrants = append(a.Entrants, p)
	return nil
}
func enabledTeamIndexes(a *models.TeamsActivity) []int {
	indexes := []int{}
	for i, t := range a.Teams {
		if !t.Disabled {
			indexes = append(indexes, i)
		}
	}
	return indexes
}
func AssignTeamsEntrant(a *models.TeamsActivity, participantID, teamID string, self bool) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	if self && (a.Status != "setup" || a.Config.Method != "choice") {
		return teamsError("Team selection is controlled by the admin")
	}
	i := entrantIndex(a, participantID)
	if i < 0 {
		return teamsError("Enter the activity first")
	}
	if teamID != "" {
		idx := TeamIndex(a, teamID)
		if idx < 0 {
			return teamsError("Team not found in this activity")
		}
		if a.Teams[idx].Disabled {
			return teamsError("This team is turned off")
		}
	}
	a.Entrants[i].TeamID = teamID
	PruneRoleAssignments(a)
	return nil
}

var teamColors = []string{"#3B82F6", "#EF4444", "#22C55E", "#F59E0B", "#8B5CF6", "#EC4899", "#14B8A6", "#F97316"}

func SaveActivityTeam(a *models.TeamsActivity, t models.ActivityTeam) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	t.Name = strings.TrimSpace(t.Name)
	i := TeamIndex(a, t.ID)
	isNew := i < 0
	if t.Name == "" {
		if !isNew {
			return teamsError("Provide a team name")
		}
		t.Name = fmt.Sprintf("Team %d", len(a.Teams)+1)
	}
	if len(t.Name) > 120 {
		return teamsError("Provide a team name")
	}
	if t.Color == "" {
		if isNew {
			t.Color = teamColors[len(a.Teams)%len(teamColors)]
		} else {
			t.Color = a.Teams[i].Color
		}
	}
	if len(t.Color) != 7 || t.Color[0] != '#' {
		return teamsError("Use a hex team color")
	}
	for _, char := range t.Color[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", char) {
			return teamsError("Use a hex team color")
		}
	}
	wasDisabled := false
	if !isNew {
		wasDisabled = a.Teams[i].Disabled
		if t.Disabled && !wasDisabled && a.Status != "setup" {
			return teamsError("Teams can be turned off only during setup")
		}
	}
	if i >= 0 {
		a.Teams[i] = t
	} else {
		a.Teams = append(a.Teams, t)
	}
	if !isNew && t.Disabled && !wasDisabled {
		for j := range a.Entrants {
			if a.Entrants[j].TeamID == t.ID {
				a.Entrants[j].TeamID = ""
			}
		}
		PruneRoleAssignments(a)
	}
	return nil
}
func DeleteActivityTeam(a *models.TeamsActivity, id string) error {
	if err := ensureEditable(a); err != nil {
		return err
	}
	i := TeamIndex(a, id)
	if i < 0 {
		return teamsError("Team not found")
	}
	for _, award := range a.Awards {
		if award.TeamID == id {
			return teamsError("A team with award history cannot be deleted")
		}
	}
	a.Teams = append(a.Teams[:i], a.Teams[i+1:]...)
	for i := range a.Entrants {
		if a.Entrants[i].TeamID == id {
			a.Entrants[i].TeamID = ""
		}
	}
	PruneRoleAssignments(a)
	return nil
}
func DistributeTeams(a *models.TeamsActivity, reshuffle bool) error {
	if a.Status != "setup" {
		return teamsError("Random distribution is available during setup")
	}
	if a.Config.Method != "random" {
		return teamsError("Choose random formation first")
	}
	if len(a.Entrants) == 0 {
		return teamsError("No participants have entered")
	}
	// The team cards on screen are the source of truth: distribution always
	// targets the enabled cards exactly as they are. The configured count
	// only auto-creates cards when the admin has enabled none yet.
	enabled := enabledTeamIndexes(a)
	if len(enabled) == 0 {
		count := a.Config.TeamCount
		if count == 0 && a.Config.TargetSize > 0 {
			count = (len(a.Entrants) + a.Config.TargetSize - 1) / a.Config.TargetSize
		}
		if count == 0 {
			return teamsError("Create or enable at least one team first")
		}
		if count > 200 {
			return teamsError("Use at most 200 teams")
		}
		for len(enabled) < count {
			i := len(a.Teams)
			a.Teams = append(a.Teams, models.ActivityTeam{ID: utils.NewID(), Name: fmt.Sprintf("Team %d", i+1), Color: teamColors[i%len(teamColors)]})
			enabled = append(enabled, i)
		}
	}
	enabledSet := make(map[string]bool, len(enabled))
	for _, i := range enabled {
		enabledSet[a.Teams[i].ID] = true
	}
	counts := make(map[string]int, len(enabled))
	pending := []int{}
	for i, p := range a.Entrants {
		if reshuffle || !enabledSet[p.TeamID] {
			pending = append(pending, i)
		} else {
			counts[p.TeamID]++
		}
	}
	rand.Shuffle(len(pending), func(i, j int) { pending[i], pending[j] = pending[j], pending[i] })
	for _, i := range pending {
		best := enabled[0]
		for _, j := range enabled[1:] {
			if counts[a.Teams[j].ID] < counts[a.Teams[best].ID] {
				best = j
			}
		}
		id := a.Teams[best].ID
		a.Entrants[i].TeamID = id
		counts[id]++
	}
	PruneRoleAssignments(a)
	return nil
}
func TransitionTeams(a *models.TeamsActivity, action string) error {
	switch action {
	case "start":
		if a.Status == "live" {
			return nil
		}
		if a.Status != "setup" {
			return teamsError("Only setup activities can start")
		}
		if len(enabledTeamIndexes(a)) == 0 {
			return teamsError("Create or enable at least one team before starting")
		}
		a.Status = "live"
	case "complete":
		if a.Status == "completed" {
			return nil
		}
		if a.Status != "live" {
			return teamsError("Start the activity before completing")
		}
		now := time.Now()
		a.Status = "completed"
		a.FinishedAt = &now
		if a.Presentation != nil {
			a.Presentation.View = "teams"
		}
	case "reopen":
		if a.Status == "live" {
			return nil
		}
		if a.Status != "completed" {
			return teamsError("Only completed activities can reopen")
		}
		a.Status = "live"
		a.FinishedAt = nil
	default:
		return teamsError("Unknown lifecycle action")
	}
	return nil
}

func SetTeamsPresentation(a *models.TeamsActivity, view string, questionIndex int, totalQuestions int) error {
	view = strings.TrimSpace(view)
	if view == "" {
		view = "teams"
	}
	if view != "teams" && view != "question" && view != "answer" {
		return teamsError("Choose teams, question or answer presentation view")
	}
	if view == "teams" {
		idx := questionIndex
		if totalQuestions <= 0 || idx < 0 {
			idx = 0
		} else if idx >= totalQuestions {
			idx = totalQuestions - 1
		}
		a.Presentation = &models.TeamsPresentationState{
			View:          "teams",
			QuestionIndex: idx,
		}
		return nil
	}
	if a.Status == "completed" {
		return teamsError("Reopen the activity to control the presentation")
	}
	if totalQuestions <= 0 {
		return teamsError("Attach a quiz presentation before showing slides")
	}
	if questionIndex < 0 || questionIndex >= totalQuestions {
		return teamsError("Question index is out of range")
	}
	a.Presentation = &models.TeamsPresentationState{
		View:          view,
		QuestionIndex: questionIndex,
	}
	return nil
}
func AwardTeam(a *models.TeamsActivity, award models.TeamAward) error {
	if award.RequestID == "" || len(award.RequestID) > 120 {
		return teamsError("A request ID is required")
	}
	for _, old := range a.Awards {
		if old.RequestID == award.RequestID {
			if old.TeamID != award.TeamID || old.Points != award.Points || old.Reason != award.Reason || old.ReversesID != award.ReversesID {
				return teamsError("Request ID was already used for a different award")
			}
			return nil
		}
	}
	if a.Status != "live" {
		return teamsError("Awards require a live activity")
	}
	idx := TeamIndex(a, award.TeamID)
	if idx < 0 {
		return teamsError("Team not found in this activity")
	}
	if a.Teams[idx].Disabled {
		return teamsError("This team is turned off")
	}
	if award.Points == 0 || award.Points > 1000000 || award.Points < -1000000 {
		return teamsError("Use nonzero whole points up to 1000000")
	}
	if len(award.Reason) > 500 {
		return teamsError("Reason is too long")
	}
	award.Recipients = []string{}
	for _, p := range a.Entrants {
		if p.TeamID == award.TeamID {
			award.Recipients = append(award.Recipients, p.ParticipantID)
		}
	}
	if len(award.Recipients) == 0 {
		return teamsError("Empty teams cannot receive awards")
	}
	award.CreatedAt = time.Now()
	a.Awards = append(a.Awards, award)
	return nil
}
func UndoTeamAward(a *models.TeamsActivity, id, requestID, actorID, newID string) error {
	if requestID == "" || len(requestID) > 120 {
		return teamsError("A request ID is required")
	}
	for _, old := range a.Awards {
		if old.RequestID == requestID {
			if old.ReversesID == id {
				return nil
			}
			return teamsError("Request ID was already used for a different award")
		}
	}
	if a.Status != "live" {
		return teamsError("Reopen the activity to correct awards")
	}
	for _, old := range a.Awards {
		if old.ReversesID == id {
			return teamsError("This award was already undone")
		}
	}
	for _, old := range a.Awards {
		if old.ID == id {
			if old.ReversesID != "" {
				return teamsError("Corrections cannot be undone")
			}
			correction := models.TeamAward{ID: newID, RequestID: requestID, TeamID: old.TeamID, Points: -old.Points, Reason: "Undo: " + old.Reason, Recipients: slices.Clone(old.Recipients), ActorID: actorID, CreatedAt: time.Now(), ReversesID: id}
			a.Awards = append(a.Awards, correction)
			return nil
		}
	}
	return teamsError("Award not found")
}
func WholeTeamsPoints(points *float64) (int, error) {
	if points == nil || math.IsNaN(*points) || math.IsInf(*points, 0) || math.Trunc(*points) != *points || *points > 1000000 || *points < -1000000 || *points == 0 {
		return 0, teamsError("Use nonzero whole points up to 1000000")
	}
	return int(*points), nil
}

func GuardTeamsModuleDeletion(ctx context.Context, store TeamsActivityStore, eventID, moduleID string) error {
	for i := 0; i < 24; i++ {
		a, err := store.Get(ctx, eventID, moduleID)
		if errors.Is(err, database.ErrNotFound) {
			a = NewTeamsActivity(eventID, moduleID, "", models.TeamsConfig{})
			a.Deleted = true
			err = store.Create(ctx, a)
			if errors.Is(err, database.ErrConflict) {
				continue
			}
			return err
		}
		if err != nil {
			return err
		}
		if len(a.Awards) > 0 {
			return teamsError("This Teams activity contains awards; deactivate it instead of deleting it")
		}
		revision := a.Revision
		a.Revision++
		a.Deleted = true
		ok, err := store.CompareAndSwap(ctx, a, revision)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	return ErrTeamsConflict
}

func TeamsActivityResult(a *models.TeamsActivity) map[string]any {
	_, scores := a.Scores()
	teams := []map[string]any{}
	for _, row := range a.Standings() {
		members := []map[string]any{}
		for _, p := range row.Members {
			members = append(members, map[string]any{"id": p.ParticipantID, "nickname": p.Name, "points": scores[p.ParticipantID]})
		}
		teams = append(teams, map[string]any{"id": row.ID, "name": row.Name, "color": row.Color, "score": row.Score, "rank": row.Rank, "members": members})
	}
	people := []map[string]any{}
	for _, p := range a.Entrants {
		people = append(people, map[string]any{"id": p.ParticipantID, "nickname": p.Name, "teamId": p.TeamID, "points": scores[p.ParticipantID]})
	}
	return map[string]any{"eventId": a.EventID, "moduleId": a.ModuleID, "moduleName": a.Name, "status": a.Status, "finishedAt": a.FinishedAt, "teams": teams, "participants": people, "awards": a.Awards}
}
