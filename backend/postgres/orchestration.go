package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/models"
)

func scanTemplate(row scanner) (*models.Template, error) {
	var v models.Template
	var data []byte
	var sgSlug, sgTitle, sgDesc *string
	var sgPublished, sgLB *bool
	var sgSort *int
	var sgConfigRaw []byte
	if err := row.Scan(&v.ID, &v.Name, &v.Description, &v.ModuleType, &data, &v.OwnerUserID, &v.Visibility, &v.CreatedAt,
		&sgSlug, &sgTitle, &sgDesc, &sgPublished, &sgLB, &sgSort, &sgConfigRaw); err != nil {
		return nil, translate(err)
	}
	if err := unmarshal(data, &v.Data); err != nil {
		return nil, err
	}
	if sgSlug != nil {
		cfg := &models.TemplateSoloConfig{
			Enabled:            sgPublished != nil && *sgPublished,
			Slug:               *sgSlug,
			LeaderboardEnabled: sgLB,
			SortOrder:          sgSort,
		}
		if sgTitle != nil {
			cfg.Title = *sgTitle
		}
		if sgDesc != nil {
			cfg.Description = *sgDesc
		}
		if len(sgConfigRaw) > 0 {
			var cfgMap map[string]any
			if err := unmarshal(sgConfigRaw, &cfgMap); err == nil {
				if val, ok := cfgMap["useQuestionTimers"].(bool); ok {
					cfg.UseQuestionTimers = &val
				}
				if val, ok := cfgMap["shuffleQuestions"].(bool); ok {
					cfg.ShuffleQuestions = val
				}
				if val, ok := cfgMap["showCorrectAnswer"].(bool); ok {
					cfg.ShowCorrectAnswer = &val
				}
			}
		}
		v.SoloConfig = cfg
	}
	return &v, nil
}

const templateColumns = `t.id::text,t.name,t.description,t.module_type,t.data,COALESCE(t.owner_user_id,''),t.visibility,t.created_at,sg.slug,sg.title,sg.description,sg.is_published,sg.leaderboard_enabled,sg.sort_order,sg.config`

func (s *Store) CreateTemplate(ctx context.Context, v *models.Template) error {
	data, err := marshal(v.Data)
	if err != nil {
		return err
	}
	visibility := v.Visibility
	if visibility == "" {
		visibility = models.TemplateVisibilityPublic
	}
	v.Visibility = visibility
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `INSERT INTO templates(id,name,description,module_type,data,owner_user_id,visibility,created_at) VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8)`, v.ID, v.Name, v.Description, v.ModuleType, data, v.OwnerUserID, visibility, v.CreatedAt); err != nil {
		return translate(err)
	}
	if v.SoloConfig != nil {
		if err = upsertTemplateSoloGameTx(ctx, tx, v); err != nil {
			return err
		}
	}
	return translate(tx.Commit(ctx))
}
func (s *Store) TemplateByID(ctx context.Context, id string) (*models.Template, error) {
	return scanTemplate(s.Pool.QueryRow(ctx, `SELECT `+templateColumns+` FROM templates t LEFT JOIN solo_games sg ON sg.template_id = t.id WHERE t.id=$1`, id))
}
func (s *Store) Templates(ctx context.Context) ([]models.Template, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+templateColumns+` FROM templates t LEFT JOIN solo_games sg ON sg.template_id = t.id ORDER BY t.created_at,t.id`)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := []models.Template{}
	for rows.Next() {
		v, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}
func (s *Store) TemplatesForUser(ctx context.Context, ownerUserID string, includeAll bool) ([]models.Template, error) {
	if includeAll {
		return s.Templates(ctx)
	}
	rows, err := s.Pool.Query(ctx, `SELECT `+templateColumns+` FROM templates t LEFT JOIN solo_games sg ON sg.template_id = t.id WHERE t.visibility='public' OR t.owner_user_id=$1 ORDER BY t.created_at,t.id`, ownerUserID)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := []models.Template{}
	for rows.Next() {
		v, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}
func (s *Store) UpdateTemplate(ctx context.Context, id string, v *models.Template) error {
	data, err := marshal(v.Data)
	if err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE templates SET name=$2,description=$3,module_type=$4,data=$5,visibility=COALESCE(NULLIF($6,''), visibility),owner_user_id=COALESCE(NULLIF($7,''), owner_user_id) WHERE id=$1`, id, v.Name, v.Description, v.ModuleType, data, v.Visibility, v.OwnerUserID)
	if err := affected(tag, err); err != nil {
		return err
	}
	if v.SoloConfig != nil {
		vCopy := *v
		vCopy.ID = id
		if err = upsertTemplateSoloGameTx(ctx, tx, &vCopy); err != nil {
			return err
		}
	}
	return translate(tx.Commit(ctx))
}
func (s *Store) DeleteTemplate(ctx context.Context, id string) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM templates WHERE id=$1`, id)
	return affected(tag, err)
}

func (s *Store) InsertResponse(ctx context.Context, v *models.Response) error {
	if v.ID == "" {
		v.ID = uuid.NewString()
	}
	v.ResolveOtherAnswers()
	data, err := marshal(v.Data)
	if err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	name, _ := v.Data["step_welcome_name"].(string)
	name = strings.TrimSpace(name)
	if v.UserID != "" && name != "" {
		_, err = tx.Exec(ctx, `INSERT INTO participants(event_id,id,display_name,normalized_name,profile,status,created_at,updated_at) VALUES ($1,$2,$3,$4,'{}','joined',$5,$5) ON CONFLICT(event_id,id) DO UPDATE SET display_name=CASE WHEN participants.display_name='' THEN excluded.display_name ELSE participants.display_name END, normalized_name=CASE WHEN participants.display_name='' THEN excluded.normalized_name ELSE participants.normalized_name END,updated_at=excluded.updated_at`, v.EventID, v.UserID, name, strings.ToLower(name), v.CreatedAt)
		if err != nil {
			return translate(err)
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO responses(id,event_id,module_id,user_id,data,created_at) VALUES ($1,$2,$3,$4,$5,$6)`, v.ID, v.EventID, v.ModuleID, v.UserID, data, v.CreatedAt); err != nil {
		return translate(err)
	}
	return translate(tx.Commit(ctx))
}

func scanResponse(row scanner) (models.Response, error) {
	var v models.Response
	var data []byte
	if err := row.Scan(&v.ID, &v.EventID, &v.ModuleID, &v.UserID, &data, &v.CreatedAt); err != nil {
		return v, translate(err)
	}
	return v, unmarshal(data, &v.Data)
}
func (s *Store) Responses(ctx context.Context, eventID, moduleID string) ([]models.Response, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id::text,event_id::text,module_id::text,user_id,data,created_at FROM responses WHERE event_id=$1 AND module_id=$2 ORDER BY created_at,id`, eventID, moduleID)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := []models.Response{}
	for rows.Next() {
		v, err := scanResponse(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) UpdateResponse(ctx context.Context, eventID, moduleID, responseID string, data map[string]any) (bool, error) {
	raw, err := marshal(data)
	if err != nil {
		return false, err
	}
	tag, err := s.Pool.Exec(ctx, `UPDATE responses SET data=$4 WHERE event_id=$1 AND module_id=$2 AND id=$3`, eventID, moduleID, responseID, raw)
	return tag.RowsAffected() > 0, translate(err)
}

func (s *Store) SaveTeamResult(ctx context.Context, v *models.TeamResult) error {
	if v.FinishedAt.IsZero() {
		v.FinishedAt = time.Now().UTC()
	}
	teams, err := marshal(v.Teams)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO team_results(id,event_id,module_id,module_name,finished_at,teams) VALUES ($1,$2,$3,$4,$5,$6)`, uuid.NewString(), v.EventID, v.ModuleID, v.ModuleName, v.FinishedAt, teams)
	return translate(err)
}
func scanTeamResult(row scanner) (models.TeamResult, error) {
	var v models.TeamResult
	var teams []byte
	if err := row.Scan(&v.EventID, &v.ModuleID, &v.ModuleName, &v.FinishedAt, &teams); err != nil {
		return v, translate(err)
	}
	return v, unmarshal(teams, &v.Teams)
}
func (s *Store) TeamResults(ctx context.Context, eventID, moduleID string) ([]models.TeamResult, error) {
	rows, err := s.Pool.Query(ctx, `SELECT event_id::text,module_id::text,module_name,finished_at,teams FROM team_results WHERE event_id=$1 AND ($2='' OR module_id=NULLIF($2,'')::uuid) ORDER BY finished_at DESC,id`, eventID, moduleID)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := []models.TeamResult{}
	for rows.Next() {
		v, err := scanTeamResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) DeleteTeamResults(ctx context.Context, moduleID string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM team_results WHERE module_id=$1`, moduleID)
	return translate(err)
}
