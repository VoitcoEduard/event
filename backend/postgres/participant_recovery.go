package postgres

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/user/go-expo-sample/backend/models"
)

const (
	recoveryCodeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	recoveryCodeLength   = 6
)

type ParticipantRecoveryToken struct {
	ID            string    `json:"id"`
	EventID       string    `json:"eventId"`
	ParticipantID string    `json:"participantId"`
	DisplayName   string    `json:"displayName"`
	Code          string    `json:"code"`
	Token         string    `json:"token"`
	ExpiresAt     time.Time `json:"expiresAt"`
}

type ParticipantRelink struct {
	RelinkID          string    `json:"relinkId"`
	EventID           string    `json:"eventId"`
	FromParticipantID string    `json:"fromParticipantId"`
	ToParticipantID   string    `json:"toParticipantId"`
	TargetDisplayName string    `json:"targetDisplayName"`
	ExpiresAt         time.Time `json:"expiresAt"`
}

type RelinkClaimResult struct {
	Participant            *models.Participant
	UpdatedTeamsActivities []*models.TeamsActivity
}

func NormalizeRecoveryCode(raw string) string {
	cleaned := strings.ToUpper(strings.TrimSpace(raw))
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	return cleaned
}

func hashCredential(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func randomHexToken(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func randomRecoveryCode() (string, error) {
	max := big.NewInt(int64(len(recoveryCodeAlphabet)))
	var b strings.Builder
	b.Grow(recoveryCodeLength)
	for i := 0; i < recoveryCodeLength; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(recoveryCodeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

func (s *Store) CreateParticipantRecoveryToken(ctx context.Context, eventID, participantID string, ttl time.Duration) (*ParticipantRecoveryToken, error) {
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Global lock order: participants first, then recovery tokens.
	var displayName string
	var status models.ParticipantStatus
	if err := tx.QueryRow(ctx, `SELECT display_name, status FROM participants WHERE event_id=$1 AND id=$2 FOR UPDATE`, eventID, participantID).Scan(&displayName, &status); err != nil {
		return nil, translate(err)
	}
	if status == models.ParticipantStatusMerged {
		return nil, ErrConflict
	}

	now := time.Now().UTC()
	// Clean up expired unused tokens (uses expires_at partial index) and supersede any prior active token for this participant.
	if _, err := tx.Exec(ctx, `DELETE FROM participant_recovery_tokens WHERE (used_at IS NULL AND expires_at <= $1) OR (event_id=$2 AND participant_id=$3 AND used_at IS NULL)`, now, eventID, participantID); err != nil {
		return nil, translate(err)
	}

	expiresAt := now.Add(ttl)
	for attempt := 0; attempt < 8; attempt++ {
		code, err := randomRecoveryCode()
		if err != nil {
			return nil, err
		}
		token, err := randomHexToken(16)
		if err != nil {
			return nil, err
		}
		codeHash := hashCredential(code)
		tokenHash := hashCredential(token)
		id := uuid.NewString()

		if _, err := tx.Exec(ctx, `SAVEPOINT sp_recovery_insert`); err != nil {
			return nil, translate(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO participant_recovery_tokens(id,event_id,participant_id,code_hash,token_hash,expires_at,created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, eventID, participantID, codeHash, tokenHash, expiresAt, now)
		if err != nil {
			if _, rbErr := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT sp_recovery_insert`); rbErr != nil {
				return nil, translate(rbErr)
			}
			if errors.Is(translate(err), ErrConflict) {
				continue
			}
			return nil, translate(err)
		}
		if _, err := tx.Exec(ctx, `RELEASE SAVEPOINT sp_recovery_insert`); err != nil {
			return nil, translate(err)
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, translate(err)
		}
		return &ParticipantRecoveryToken{
			ID:            id,
			EventID:       eventID,
			ParticipantID: participantID,
			DisplayName:   displayName,
			Code:          code,
			Token:         token,
			ExpiresAt:     expiresAt,
		}, nil
	}
	return nil, ErrConflict
}

func (s *Store) RedeemParticipantRecoveryToken(ctx context.Context, rawToken, rawCode, expectedEventID string) (*models.Participant, error) {
	token := strings.TrimSpace(rawToken)
	code := NormalizeRecoveryCode(rawCode)
	if token == "" && len(code) != recoveryCodeLength {
		return nil, ErrNotFound
	}

	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	now := time.Now().UTC()
	// Step 1: non-locking lookup so we can lock participants BEFORE token rows (global lock order).
	var rowID, eventID, participantID string
	if token != "" {
		tokenHash := hashCredential(token)
		err = tx.QueryRow(ctx, `SELECT id::text, event_id::text, participant_id FROM participant_recovery_tokens
			WHERE token_hash=$1 AND used_at IS NULL AND expires_at>$2`, tokenHash, now).Scan(&rowID, &eventID, &participantID)
	} else if expectedEventID != "" {
		codeHash := hashCredential(code)
		err = tx.QueryRow(ctx, `SELECT id::text, event_id::text, participant_id FROM participant_recovery_tokens
			WHERE event_id=$1 AND code_hash=$2 AND used_at IS NULL AND expires_at>$3`, expectedEventID, codeHash, now).Scan(&rowID, &eventID, &participantID)
	} else {
		codeHash := hashCredential(code)
		err = tx.QueryRow(ctx, `SELECT id::text, event_id::text, participant_id FROM participant_recovery_tokens
			WHERE code_hash=$1 AND used_at IS NULL AND expires_at>$2`, codeHash, now).Scan(&rowID, &eventID, &participantID)
	}
	if err != nil {
		return nil, translate(err)
	}
	if expectedEventID != "" && eventID != expectedEventID {
		return nil, ErrNotFound
	}

	// Step 2: lock target participant first.
	var status models.ParticipantStatus
	if err := tx.QueryRow(ctx, `SELECT status FROM participants WHERE event_id=$1 AND id=$2 FOR UPDATE`, eventID, participantID).Scan(&status); err != nil {
		return nil, translate(err)
	}
	if status == models.ParticipantStatusMerged {
		return nil, ErrConflict
	}

	// Step 3: lock and verify the token row is still unused & unexpired.
	var lockedID string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM participant_recovery_tokens
		WHERE id=$1 AND used_at IS NULL AND expires_at>$2 FOR UPDATE`, rowID, now).Scan(&lockedID); err != nil {
		return nil, translate(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE participant_recovery_tokens SET used_at=$2 WHERE id=$1`, lockedID, now); err != nil {
		return nil, translate(err)
	}

	// Cancel any pending relinks involving this participant so a stale relink cannot later overwrite this fresh session.
	if _, err := tx.Exec(ctx, `DELETE FROM participant_relinks WHERE event_id=$1 AND consumed_at IS NULL AND (from_participant_id=$2 OR to_participant_id=$2)`, eventID, participantID); err != nil {
		return nil, translate(err)
	}

	newSecret, err := newParticipantSecret()
	if err != nil {
		return nil, err
	}
	secretHash := hashCredential(newSecret)
	p, err := scanParticipant(tx.QueryRow(ctx, `UPDATE participants
		SET secret_hash=$3, updated_at=$4
		WHERE event_id=$1 AND id=$2
		RETURNING `+participantColumns, eventID, participantID, secretHash, now))
	if err != nil {
		return nil, err
	}
	p.JoinSecret = newSecret

	if err := tx.Commit(ctx); err != nil {
		return nil, translate(err)
	}
	return p, nil
}

func (s *Store) CreateParticipantRelink(ctx context.Context, eventID, fromParticipantID, toParticipantID string, ttl time.Duration) (*ParticipantRelink, error) {
	if fromParticipantID == "" || toParticipantID == "" || fromParticipantID == toParticipantID {
		return nil, ErrConflict
	}
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}

	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Global lock order: lock both participants in deterministic ID order first.
	firstID, secondID := fromParticipantID, toParticipantID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}
	rows, err := tx.Query(ctx, `SELECT `+participantColumns+`, secret_hash FROM participants WHERE event_id=$1 AND id IN ($2,$3) ORDER BY id FOR UPDATE`, eventID, firstID, secondID)
	if err != nil {
		return nil, translate(err)
	}
	type lockedParticipant struct {
		p          *models.Participant
		secretHash []byte
	}
	found := make(map[string]lockedParticipant, 2)
	for rows.Next() {
		var p models.Participant
		var profile []byte
		var secretHash []byte
		if scanErr := rows.Scan(&p.ID, &p.EventID, &p.JoinKey, &p.DisplayName, &p.NormalizedName, &p.TeamID, &profile, &p.Status, &p.CreatedAt, &p.UpdatedAt, &secretHash); scanErr != nil {
			rows.Close()
			return nil, translate(scanErr)
		}
		if err := unmarshal(profile, &p.Profile); err != nil {
			rows.Close()
			return nil, err
		}
		found[p.ID] = lockedParticipant{p: &p, secretHash: secretHash}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	fromLocked, okFrom := found[fromParticipantID]
	toLocked, okTo := found[toParticipantID]
	if !okFrom || !okTo {
		return nil, ErrNotFound
	}
	if fromLocked.p.Status == models.ParticipantStatusMerged || toLocked.p.Status == models.ParticipantStatusMerged {
		return nil, ErrConflict
	}
	// Fail closed: devices without a participant secret cannot authenticate a relink claim (use QR/Code recovery instead).
	if len(fromLocked.secretHash) == 0 {
		return nil, ErrConflict
	}

	now := time.Now().UTC()
	// Opportunistically purge expired unconsumed relinks and old consumed relinks for this event.
	if _, err := tx.Exec(ctx, `DELETE FROM participant_relinks WHERE event_id=$1 AND ((consumed_at IS NULL AND expires_at <= $2) OR (consumed_at IS NOT NULL AND consumed_at <= $3))`, eventID, now, now.Add(-24*time.Hour)); err != nil {
		return nil, translate(err)
	}

	relinkID := uuid.NewString()
	expiresAt := now.Add(ttl)

	// Note: do NOT flip fromParticipant to 'merged' here; it only becomes merged once the device actually claims the relink.
	if _, err := tx.Exec(ctx, `INSERT INTO participant_relinks(event_id,from_participant_id,to_participant_id,relink_id,expires_at,consumed_at,created_at)
		VALUES ($1,$2,$3,$4,$5,NULL,$6)
		ON CONFLICT (event_id, from_participant_id) DO UPDATE SET
			to_participant_id=EXCLUDED.to_participant_id,
			relink_id=EXCLUDED.relink_id,
			expires_at=EXCLUDED.expires_at,
			consumed_at=NULL,
			created_at=EXCLUDED.created_at`,
		eventID, fromParticipantID, toParticipantID, relinkID, expiresAt, now); err != nil {
		return nil, translate(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, translate(err)
	}
	return &ParticipantRelink{
		RelinkID:          relinkID,
		EventID:           eventID,
		FromParticipantID: fromParticipantID,
		ToParticipantID:   toParticipantID,
		TargetDisplayName: toLocked.p.DisplayName,
		ExpiresAt:         expiresAt,
	}, nil
}

func (s *Store) GetPendingParticipantRelink(ctx context.Context, eventID, fromParticipantID string) (*ParticipantRelink, error) {
	if eventID == "" || fromParticipantID == "" {
		return nil, ErrNotFound
	}
	var relink ParticipantRelink
	err := s.Pool.QueryRow(ctx, `SELECT r.relink_id::text, r.event_id::text, r.from_participant_id, r.to_participant_id, p.display_name, r.expires_at
		FROM participant_relinks r
		JOIN participants p ON p.event_id=r.event_id AND p.id=r.to_participant_id
		WHERE r.event_id=$1 AND r.from_participant_id=$2 AND r.consumed_at IS NULL AND r.expires_at>$3 AND p.status<>'merged'`,
		eventID, fromParticipantID, time.Now().UTC()).Scan(
		&relink.RelinkID,
		&relink.EventID,
		&relink.FromParticipantID,
		&relink.ToParticipantID,
		&relink.TargetDisplayName,
		&relink.ExpiresAt,
	)
	if err != nil {
		return nil, translate(err)
	}
	return &relink, nil
}

func migrateTeamsActivityParticipant(a *models.TeamsActivity, fromID, toID, toName string) bool {
	if a == nil || fromID == "" || toID == "" || fromID == toID {
		return false
	}
	changed := false
	fromIdx := -1
	toIdx := -1
	for i := range a.Entrants {
		if a.Entrants[i].ParticipantID == fromID {
			fromIdx = i
		}
		if a.Entrants[i].ParticipantID == toID {
			toIdx = i
		}
	}
	if fromIdx >= 0 {
		changed = true
		if toIdx >= 0 {
			// Target is already an entrant; carry team only if target was unassigned.
			if a.Entrants[toIdx].TeamID == "" && a.Entrants[fromIdx].TeamID != "" {
				a.Entrants[toIdx].TeamID = a.Entrants[fromIdx].TeamID
			}
			a.Entrants = append(a.Entrants[:fromIdx], a.Entrants[fromIdx+1:]...)
		} else {
			a.Entrants[fromIdx].ParticipantID = toID
			if strings.TrimSpace(toName) != "" {
				a.Entrants[fromIdx].Name = toName
			}
		}
	}

	// Deduplicate/migrate SourceMembers
	hasToSource := false
	for _, sm := range a.SourceMembers {
		if sm.ParticipantID == toID {
			hasToSource = true
			break
		}
	}
	if len(a.SourceMembers) > 0 {
		nextSource := a.SourceMembers[:0]
		for _, sm := range a.SourceMembers {
			if sm.ParticipantID == fromID {
				changed = true
				if hasToSource {
					continue
				}
				sm.ParticipantID = toID
				if strings.TrimSpace(toName) != "" {
					sm.Name = toName
				}
				hasToSource = true
			}
			nextSource = append(nextSource, sm)
		}
		a.SourceMembers = nextSource
	}

	// Migrate awards recipients without double-counting toID in any award.
	for i := range a.Awards {
		recs := a.Awards[i].Recipients
		if !slices.Contains(recs, fromID) {
			continue
		}
		changed = true
		hasTo := slices.Contains(recs, toID)
		nextRecs := make([]string, 0, len(recs))
		for _, id := range recs {
			if id == fromID {
				if !hasTo {
					nextRecs = append(nextRecs, toID)
					hasTo = true
				}
				continue
			}
			nextRecs = append(nextRecs, id)
		}
		a.Awards[i].Recipients = nextRecs
	}

	// Resolve current target team to keep role assignments and responders consistent.
	toTeamID := ""
	for _, e := range a.Entrants {
		if e.ParticipantID == toID {
			toTeamID = e.TeamID
			break
		}
	}
	if len(a.RoleAssignments) > 0 {
		toHasRole := false
		for _, ra := range a.RoleAssignments {
			if ra.ParticipantID == toID {
				toHasRole = true
				break
			}
		}
		nextRoles := a.RoleAssignments[:0]
		for _, ra := range a.RoleAssignments {
			if ra.ParticipantID == fromID {
				changed = true
				if toHasRole || toTeamID == "" || ra.TeamID != toTeamID {
					continue
				}
				ra.ParticipantID = toID
				toHasRole = true
			}
			nextRoles = append(nextRoles, ra)
		}
		a.RoleAssignments = nextRoles
	}
	for teamID, pid := range a.DefaultResponders {
		if pid == fromID {
			changed = true
			if teamID == toTeamID && toTeamID != "" {
				a.DefaultResponders[teamID] = toID
			} else {
				delete(a.DefaultResponders, teamID)
			}
		}
	}
	for modID, byTeam := range a.ModuleResponders {
		for teamID, pid := range byTeam {
			if pid == fromID {
				changed = true
				if teamID == toTeamID && toTeamID != "" {
					byTeam[teamID] = toID
				} else {
					delete(byTeam, teamID)
				}
			}
		}
		if len(byTeam) == 0 {
			delete(a.ModuleResponders, modID)
		}
	}
	return changed
}

func (s *Store) ClaimParticipantRelink(ctx context.Context, eventID, fromParticipantID, fromSecret, expectedRelinkID string) (*RelinkClaimResult, error) {
	if eventID == "" || fromParticipantID == "" {
		return nil, ErrNotFound
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	now := time.Now().UTC()
	// Step 1: non-locking lookup of target ID so we can acquire locks in deterministic global order (participants -> relinks).
	var toParticipantID string
	err = tx.QueryRow(ctx, `SELECT to_participant_id FROM participant_relinks
		WHERE event_id=$1 AND from_participant_id=$2 AND consumed_at IS NULL AND expires_at>$3`,
		eventID, fromParticipantID, now).Scan(&toParticipantID)
	if err != nil {
		return nil, translate(err)
	}

	// Step 2: lock both participant rows in deterministic ID order.
	firstID, secondID := fromParticipantID, toParticipantID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}
	pRows, err := tx.Query(ctx, `SELECT id, status, secret_hash FROM participants WHERE event_id=$1 AND id IN ($2,$3) ORDER BY id FOR UPDATE`, eventID, firstID, secondID)
	if err != nil {
		return nil, translate(err)
	}
	type lockInfo struct {
		status     models.ParticipantStatus
		secretHash []byte
	}
	locked := make(map[string]lockInfo, 2)
	for pRows.Next() {
		var id string
		var st models.ParticipantStatus
		var sh []byte
		if scanErr := pRows.Scan(&id, &st, &sh); scanErr != nil {
			pRows.Close()
			return nil, translate(scanErr)
		}
		locked[id] = lockInfo{status: st, secretHash: sh}
	}
	err = pRows.Err()
	pRows.Close()
	if err != nil {
		return nil, err
	}
	fromInfo, okFrom := locked[fromParticipantID]
	toInfo, okTo := locked[toParticipantID]
	if !okFrom || !okTo {
		return nil, ErrNotFound
	}
	// Fail closed: require valid non-empty secret proof for the duplicate device.
	providedHash := hashCredential(fromSecret)
	if len(fromInfo.secretHash) == 0 || fromSecret == "" || len(fromInfo.secretHash) != len(providedHash) || subtle.ConstantTimeCompare(fromInfo.secretHash, providedHash) != 1 {
		return nil, ErrConflict
	}
	// Never resurrect an already-merged target.
	if toInfo.status == models.ParticipantStatusMerged {
		return nil, ErrConflict
	}

	// Step 3: lock the relink row and re-verify target and relink_id.
	var lockedToID, storedRelinkID string
	err = tx.QueryRow(ctx, `SELECT to_participant_id, relink_id::text FROM participant_relinks
		WHERE event_id=$1 AND from_participant_id=$2 AND consumed_at IS NULL AND expires_at>$3 FOR UPDATE`,
		eventID, fromParticipantID, now).Scan(&lockedToID, &storedRelinkID)
	if err != nil {
		return nil, translate(err)
	}
	if lockedToID != toParticipantID {
		return nil, ErrConflict
	}
	if expectedRelinkID != "" && expectedRelinkID != storedRelinkID {
		return nil, ErrNotFound
	}

	// Step 4: consume relink, mark duplicate merged (and clear its secret), rotate target secret.
	if _, err := tx.Exec(ctx, `UPDATE participant_relinks SET consumed_at=$3 WHERE event_id=$1 AND from_participant_id=$2`,
		eventID, fromParticipantID, now); err != nil {
		return nil, translate(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE participants SET status=$3, secret_hash=NULL, updated_at=$4 WHERE event_id=$1 AND id=$2`,
		eventID, fromParticipantID, models.ParticipantStatusMerged, now); err != nil {
		return nil, translate(err)
	}

	newSecret, err := newParticipantSecret()
	if err != nil {
		return nil, err
	}
	newHash := hashCredential(newSecret)
	p, err := scanParticipant(tx.QueryRow(ctx, `UPDATE participants
		SET secret_hash=$3, updated_at=$4
		WHERE event_id=$1 AND id=$2
		RETURNING `+participantColumns, eventID, toParticipantID, newHash, now))
	if err != nil {
		return nil, err
	}
	p.JoinSecret = newSecret

	// Step 5: migrate any data earned by the duplicate device to the target participant.
	if _, err := tx.Exec(ctx, `UPDATE responses SET user_id=$3 WHERE event_id=$1 AND user_id=$2`, eventID, fromParticipantID, toParticipantID); err != nil {
		return nil, translate(err)
	}

	// Quiz runs: merge higher score if both participated in the same run, otherwise move row.
	if _, err := tx.Exec(ctx, `UPDATE quiz_run_players dst
		SET score = GREATEST(dst.score, src.score)
		FROM quiz_run_players src
		JOIN quiz_runs r ON r.id = src.run_id
		WHERE r.event_id=$1 AND src.participant_id=$2 AND dst.run_id=src.run_id AND dst.participant_id=$3`,
		eventID, fromParticipantID, toParticipantID); err != nil {
		return nil, translate(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM quiz_run_players src
		USING quiz_runs r
		WHERE r.id = src.run_id AND r.event_id=$1 AND src.participant_id=$2
			AND EXISTS (SELECT 1 FROM quiz_run_players dst WHERE dst.run_id=src.run_id AND dst.participant_id=$3)`,
		eventID, fromParticipantID, toParticipantID); err != nil {
		return nil, translate(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE quiz_run_players src
		SET participant_id=$3
		FROM quiz_runs r
		WHERE r.id = src.run_id AND r.event_id=$1 AND src.participant_id=$2`,
		eventID, fromParticipantID, toParticipantID); err != nil {
		return nil, translate(err)
	}

	// Score entries: migrate manual and per-participant entries without PK/duplication conflicts.
	seRows, err := tx.Query(ctx, `SELECT id, module_id::text, points FROM score_entries WHERE event_id=$1 AND participant_id=$2 FOR UPDATE`, eventID, fromParticipantID)
	if err != nil {
		return nil, translate(err)
	}
	type seItem struct {
		id       string
		moduleID string
		points   float64
	}
	var scoreItems []seItem
	for seRows.Next() {
		var it seItem
		if scanErr := seRows.Scan(&it.id, &it.moduleID, &it.points); scanErr != nil {
			seRows.Close()
			return nil, translate(scanErr)
		}
		scoreItems = append(scoreItems, it)
	}
	err = seRows.Err()
	seRows.Close()
	if err != nil {
		return nil, err
	}
	for _, it := range scoreItems {
		if strings.HasPrefix(it.id, "manual:") {
			targetKeyBytes, _ := json.Marshal([]string{eventID, it.moduleID, "players", toParticipantID})
			targetKey := "manual:" + string(targetKeyBytes)
			var existingID string
			checkErr := tx.QueryRow(ctx, `SELECT id FROM score_entries WHERE id=$1 FOR UPDATE`, targetKey).Scan(&existingID)
			if checkErr == nil {
				if _, err := tx.Exec(ctx, `UPDATE score_entries SET points=points+$2, created_at=$3 WHERE id=$1`, targetKey, it.points, now); err != nil {
					return nil, translate(err)
				}
				if _, err := tx.Exec(ctx, `DELETE FROM score_entries WHERE id=$1`, it.id); err != nil {
					return nil, translate(err)
				}
			} else if errors.Is(checkErr, pgx.ErrNoRows) {
				if _, err := tx.Exec(ctx, `UPDATE score_entries SET id=$2, participant_id=$3 WHERE id=$1`, it.id, targetKey, toParticipantID); err != nil {
					return nil, translate(err)
				}
			} else {
				return nil, translate(checkErr)
			}
			continue
		}
		if strings.HasSuffix(it.id, ":"+fromParticipantID) {
			candidateID := strings.TrimSuffix(it.id, ":"+fromParticipantID) + ":" + toParticipantID
			var existingID string
			checkErr := tx.QueryRow(ctx, `SELECT id FROM score_entries WHERE id=$1 FOR UPDATE`, candidateID).Scan(&existingID)
			if checkErr == nil {
				// Target already credited for the same team answer; remove duplicate entry.
				if _, err := tx.Exec(ctx, `DELETE FROM score_entries WHERE id=$1`, it.id); err != nil {
					return nil, translate(err)
				}
				continue
			} else if !errors.Is(checkErr, pgx.ErrNoRows) {
				return nil, translate(checkErr)
			}
			if _, err := tx.Exec(ctx, `UPDATE score_entries SET id=$2, participant_id=$3 WHERE id=$1`, it.id, candidateID, toParticipantID); err != nil {
				return nil, translate(err)
			}
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE score_entries SET participant_id=$2 WHERE id=$1`, it.id, toParticipantID); err != nil {
			return nil, translate(err)
		}
	}

	// SimpleQuiz player -> participant links.
	if _, err := tx.Exec(ctx, `UPDATE simple_quiz_players p
		SET data = jsonb_set(p.data, '{participantId}', to_jsonb($3::text), true)
		FROM simple_quiz_sessions s
		WHERE s.module_id = p.module_id AND s.event_id=$1 AND p.data->>'participantId'=$2`,
		eventID, fromParticipantID, toParticipantID); err != nil {
		return nil, translate(err)
	}

	// TeamsActivities: deduplicate/repoint duplicate entrant, roles, responders, and awards.
	taRows, err := tx.Query(ctx, `SELECT data, revision, deleted, status FROM teams_activities WHERE event_id=$1 AND NOT deleted ORDER BY module_id FOR UPDATE`, eventID)
	if err != nil {
		return nil, translate(err)
	}
	var activities []*models.TeamsActivity
	for taRows.Next() {
		a, scanErr := scanActivity(taRows)
		if scanErr != nil {
			taRows.Close()
			return nil, scanErr
		}
		activities = append(activities, a)
	}
	err = taRows.Err()
	taRows.Close()
	if err != nil {
		return nil, err
	}
	var updatedActivities []*models.TeamsActivity
	for _, a := range activities {
		if !migrateTeamsActivityParticipant(a, fromParticipantID, toParticipantID, p.DisplayName) {
			continue
		}
		a.Revision++
		a.UpdatedAt = now
		raw, err := marshal(a)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE teams_activities SET revision=$4, data=$5 WHERE event_id=$1 AND module_id=$2 AND id=$3`,
			a.EventID, a.ModuleID, a.ID, a.Revision, raw); err != nil {
			return nil, translate(err)
		}
		updatedActivities = append(updatedActivities, a)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, translate(err)
	}
	return &RelinkClaimResult{
		Participant:            p,
		UpdatedTeamsActivities: updatedActivities,
	}, nil
}
