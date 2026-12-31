//go:build integration

package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
)

func TestParticipantRecoveryTokenRedeemAndRotation(t *testing.T) {
	ctx, db := startDB(t)
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	eventID := uuid.NewString()
	otherEventID := uuid.NewString()
	if err := db.CreateEvent(ctx, &models.Event{ID: eventID, Pin: "112233", IsActive: true, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateEvent(ctx, &models.Event{ID: otherEventID, Pin: "998877", IsActive: true, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}

	orig, err := db.JoinEventParticipant(ctx, eventID, "orig-1", "", "Ivan", nil, "")
	if err != nil || orig.JoinSecret == "" {
		t.Fatalf("join orig: %+v %v", orig, err)
	}

	tok, err := db.CreateParticipantRecoveryToken(ctx, eventID, orig.ID, 10*time.Minute)
	if err != nil {
		t.Fatalf("create recovery token: %v", err)
	}
	if len(tok.Code) != 6 || len(tok.Token) < 16 {
		t.Fatalf("unexpected token/code: %+v", tok)
	}

	// Wrong expected event must fail without consuming token.
	if _, err := db.RedeemParticipantRecoveryToken(ctx, tok.Token, "", otherEventID); !errors.Is(err, postgres.ErrNotFound) {
		t.Fatalf("wrong event redeem = %v, want ErrNotFound", err)
	}

	// Redeem via formatted lowercase code with hyphen.
	restored, err := db.RedeemParticipantRecoveryToken(ctx, "", tok.Code[:3]+"-"+tok.Code[3:], "")
	if err != nil {
		t.Fatalf("redeem by code failed: %v", err)
	}
	if restored.ID != orig.ID || restored.JoinSecret == "" || restored.JoinSecret == orig.JoinSecret {
		t.Fatalf("unexpected restored participant: %+v", restored)
	}

	// Single-use: second redeem must fail.
	if _, err := db.RedeemParticipantRecoveryToken(ctx, tok.Token, "", ""); !errors.Is(err, postgres.ErrNotFound) {
		t.Fatalf("second redeem = %v, want ErrNotFound", err)
	}

	// Old secret must be invalidated; new secret must pass proof check.
	if _, valid, err := db.CheckParticipantProof(ctx, eventID, orig.ID, orig.JoinSecret); err != nil || valid {
		t.Fatalf("old secret still valid: valid=%v err=%v", valid, err)
	}
	if has, valid, err := db.CheckParticipantProof(ctx, eventID, orig.ID, restored.JoinSecret); err != nil || !has || !valid {
		t.Fatalf("new secret invalid: has=%v valid=%v err=%v", has, valid, err)
	}

	// Expired token must fail.
	expiredTok, err := db.CreateParticipantRecoveryToken(ctx, eventID, orig.ID, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)
	if _, err := db.RedeemParticipantRecoveryToken(ctx, expiredTok.Token, "", eventID); !errors.Is(err, postgres.ErrNotFound) {
		t.Fatalf("expired token redeem = %v, want ErrNotFound", err)
	}
}

func TestParticipantRelinkClaimSecurityAndDataMigration(t *testing.T) {
	ctx, db := startDB(t)
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	eventID := uuid.NewString()
	quizModID := uuid.NewString()
	teamsModID := uuid.NewString()
	now := time.Now().UTC()
	if err := db.CreateEvent(ctx, &models.Event{
		ID: eventID, Pin: "445566", IsActive: true, CreatedAt: now,
		Modules: []models.Module{
			{ID: teamsModID, Name: "Teams", Type: models.ModuleTypeTeams},
			{ID: quizModID, Name: "Quiz", Type: models.ModuleTypeQuiz},
		},
	}); err != nil {
		t.Fatal(err)
	}

	orig, err := db.JoinEventParticipant(ctx, eventID, "orig-device", "", "Maria", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	dup, err := db.JoinEventParticipant(ctx, eventID, "new-device", "", "Maria New", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	// Secret-less participant (created via EnsureParticipant directly) must be rejected fail-closed.
	secretless, err := db.EnsureParticipant(ctx, &models.Participant{
		ID: "no-secret-device", EventID: eventID, DisplayName: "NoSecret", NormalizedName: "nosecret",
		Status: models.ParticipantStatusJoined, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateParticipantRelink(ctx, eventID, secretless.ID, orig.ID, 10*time.Minute); !errors.Is(err, postgres.ErrConflict) {
		t.Fatalf("relink secret-less participant = %v, want ErrConflict", err)
	}

	// Seed quiz score, manual score, and TeamsActivity with both orig and dup entrants.
	if err := db.SaveQuizResult(ctx, uuid.NewString(), &models.QuizResult{
		EventID: eventID, ModuleID: quizModID, FinishedAt: now,
		Players: []models.PlayerResult{{ID: dup.ID, Nickname: "Maria New", Score: 120}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.SetManualScore(ctx, eventID, quizModID, "players", orig.ID, 10); err != nil {
		t.Fatal(err)
	}
	if err := db.SetManualScore(ctx, eventID, quizModID, "players", dup.ID, 25); err != nil {
		t.Fatal(err)
	}
	teamID := uuid.NewString()
	act := &models.TeamsActivity{
		ID: uuid.NewString(), EventID: eventID, ModuleID: teamsModID, Name: "Teams", Status: "live", Revision: 1,
		Teams: []models.ActivityTeam{{ID: teamID, Name: "Blue", Color: "#3B82F6"}},
		Entrants: []models.TeamsEntrant{
			{ParticipantID: orig.ID, Name: "Maria", TeamID: teamID},
			{ParticipantID: dup.ID, Name: "Maria New", TeamID: teamID},
		},
		Awards: []models.TeamAward{
			{ID: uuid.NewString(), RequestID: "req-1", TeamID: teamID, Points: 50, Recipients: []string{orig.ID, dup.ID}, CreatedAt: now},
		},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := db.CreateTeamsActivity(ctx, act); err != nil {
		t.Fatal(err)
	}

	relink, err := db.CreateParticipantRelink(ctx, eventID, dup.ID, orig.ID, 10*time.Minute)
	if err != nil {
		t.Fatalf("create relink: %v", err)
	}
	if relink.RelinkID == "" || relink.ToParticipantID != orig.ID {
		t.Fatalf("unexpected relink: %+v", relink)
	}

	// H1: duplicate must NOT be marked merged before claim executes.
	dupBeforeClaim, err := db.Participant(ctx, eventID, dup.ID)
	if err != nil || dupBeforeClaim.Status == models.ParticipantStatusMerged {
		t.Fatalf("dup prematurely merged before claim: %+v err=%v", dupBeforeClaim, err)
	}

	// Wrong secret or wrong relinkId must fail.
	if _, err := db.ClaimParticipantRelink(ctx, eventID, dup.ID, "wrong-secret", relink.RelinkID); !errors.Is(err, postgres.ErrConflict) {
		t.Fatalf("claim with wrong secret = %v, want ErrConflict", err)
	}
	if _, err := db.ClaimParticipantRelink(ctx, eventID, dup.ID, dup.JoinSecret, uuid.NewString()); !errors.Is(err, postgres.ErrNotFound) {
		t.Fatalf("claim with wrong relinkId = %v, want ErrNotFound", err)
	}

	// Valid claim rotates target secret, marks dup merged, and migrates earned data without double-counting.
	claimRes, err := db.ClaimParticipantRelink(ctx, eventID, dup.ID, dup.JoinSecret, relink.RelinkID)
	if err != nil {
		t.Fatalf("valid claim failed: %v", err)
	}
	if claimRes.Participant.ID != orig.ID || claimRes.Participant.JoinSecret == "" || claimRes.Participant.JoinSecret == orig.JoinSecret {
		t.Fatalf("unexpected claimed participant: %+v", claimRes.Participant)
	}
	dupAfterClaim, err := db.Participant(ctx, eventID, dup.ID)
	if err != nil || dupAfterClaim.Status != models.ParticipantStatusMerged {
		t.Fatalf("dup status after claim = %+v, want merged", dupAfterClaim)
	}
	// Cannot create recovery token for merged duplicate.
	if _, err := db.CreateParticipantRecoveryToken(ctx, eventID, dup.ID, 10*time.Minute); !errors.Is(err, postgres.ErrConflict) {
		t.Fatalf("recovery token for merged dup = %v, want ErrConflict", err)
	}

	// Verify migrated scores (120 quiz + 35 merged manual + 50 deduplicated team award = 205).
	scores, err := database.LoadEventScores(ctx, db, eventID)
	if err != nil {
		t.Fatal(err)
	}
	if got := scores.PlayerTotal(orig.ID); got != 205 {
		t.Fatalf("orig total = %v, want 205", got)
	}
	if got := scores.PlayerTotal(dup.ID); got != 0 {
		t.Fatalf("dup total = %v, want 0", got)
	}
	updatedAct, err := db.TeamsActivity(ctx, eventID, teamsModID)
	if err != nil {
		t.Fatal(err)
	}
	if len(updatedAct.Entrants) != 1 || updatedAct.Entrants[0].ParticipantID != orig.ID {
		t.Fatalf("teams entrants after migration = %+v, want single orig entrant", updatedAct.Entrants)
	}
	if len(updatedAct.Awards[0].Recipients) != 1 || updatedAct.Awards[0].Recipients[0] != orig.ID {
		t.Fatalf("award recipients after migration = %+v, want deduplicated orig", updatedAct.Awards[0].Recipients)
	}
}
