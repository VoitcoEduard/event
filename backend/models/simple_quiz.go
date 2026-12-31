package models

import (
	"strings"
	"time"
)

const (
	SimpleQuizStateLobby             = "lobby"
	SimpleQuizStateQuestionOpen      = "question_open"
	SimpleQuizStateAnswersLocked     = "answers_locked"
	SimpleQuizStateBetweenQuestions  = "between_questions"
	SimpleQuizStateAnsweringFinished = "answering_finished"
	SimpleQuizStateWaitingGrading    = "waiting_grading"
	SimpleQuizStateResultsPublished  = "results_published"
	SimpleQuizStateCompleted         = "completed"
	SimpleQuizStatePaused            = "paused"
)

const (
	SimpleQuizVerdictRight       = "right"
	SimpleQuizVerdictWrong       = "wrong"
	SimpleQuizVerdictReviewLater = "review_later"
	SimpleQuizVerdictMissing     = "missing"
)

const (
	SimpleQuizAIJudgeModeDecision = "decision"
	SimpleQuizAIJudgeModeGemini   = "gemini"
)

// NormalizeSimpleQuizAIJudgeMode returns a canonical AI judge mode ("decision" or "gemini").
func NormalizeSimpleQuizAIJudgeMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case SimpleQuizAIJudgeModeGemini:
		return SimpleQuizAIJudgeModeGemini
	default:
		return SimpleQuizAIJudgeModeDecision
	}
}

const (
	SimpleQuizMaxAnswerChars   = 2000
	SimpleQuizMaxAudioClips    = 20
	SimpleQuizMaxAudioLabelLen = 80
)

type SimpleQuizQuestionSnapshot struct {
	ID                string      `json:"id"`
	Text              string      `json:"text"`
	ImageID           *string     `json:"imageId,omitempty"`
	ImageAlt          string      `json:"imageAlt,omitempty"`
	AudioClips        []AudioClip `json:"audioClips,omitempty"`
	Points            int         `json:"points"`
	TimeLimit         int         `json:"timeLimit"`
	JudgeNotes        string      `json:"judgeNotes,omitempty"`
	CorrectAnswerText string      `json:"correctAnswerText,omitempty"`
}

type SimpleQuizPlayer struct {
	ID            string    `json:"id"`
	ParticipantID string    `json:"participantId,omitempty"`
	Nickname      string    `json:"nickname"`
	Secret        string    `json:"secret,omitempty"`
	Score         int       `json:"score"`
	JoinedAt      time.Time `json:"joinedAt"`
	Connected     bool      `json:"connected"`
}

type SimpleQuizAnswer struct {
	ID            string    `json:"id"`
	PlayerID      string    `json:"playerId"`
	QuestionIndex int       `json:"questionIndex"`
	QuestionID    string    `json:"questionId"`
	Text          string    `json:"text"`
	CreatedAt     time.Time `json:"createdAt"`
	// Team fields are set only in team mode: TeamID is the answering team
	// and TeamRecipients snapshots its members at submission time.
	TeamID         string   `json:"teamId,omitempty"`
	TeamRecipients []string `json:"teamRecipients,omitempty"`
}

type SimpleQuizGradeHistoryEntry struct {
	Verdict string    `json:"verdict"`
	By      string    `json:"by"`
	At      time.Time `json:"at"`
}

type SimpleQuizGrade struct {
	AnswerID     string                        `json:"answerId"`
	Verdict      string                        `json:"verdict"`
	MutationID   string                        `json:"mutationId,omitempty"`
	UpdatedAt    time.Time                     `json:"updatedAt"`
	UpdatedBy    string                        `json:"updatedBy"`
	AIModel      string                        `json:"aiModel,omitempty"`
	AIConfidence float64                       `json:"aiConfidence,omitempty"`
	AIReason     string                        `json:"aiReason,omitempty"`
	History      []SimpleQuizGradeHistoryEntry `json:"history"`
}

type SimpleQuizPerQuestionResult struct {
	QuestionIndex int    `json:"questionIndex"`
	Verdict       string `json:"verdict"`
	PointsEarned  int    `json:"pointsEarned"`
}

type SimpleQuizPlayerResult struct {
	PlayerID      string                        `json:"playerId"`
	ParticipantID string                        `json:"-"`
	Nickname      string                        `json:"nickname"`
	TotalScore    int                           `json:"totalScore"`
	PerQuestion   []SimpleQuizPerQuestionResult `json:"perQuestion"`
}

// SimpleQuizTeamResult is one team's row in a team-mode publication: the
// team acts as a single user, so its per-question verdicts are merged from
// whichever responders submitted its answers.
type SimpleQuizTeamResult struct {
	TeamID      string                        `json:"teamId"`
	Nickname    string                        `json:"nickname"`
	Color       string                        `json:"color,omitempty"`
	TotalScore  int                           `json:"totalScore"`
	PerQuestion []SimpleQuizPerQuestionResult `json:"perQuestion"`
}

type SimpleQuizPublishedSnapshot struct {
	Version     int                      `json:"version"`
	PublishedAt time.Time                `json:"publishedAt"`
	Players     []SimpleQuizPlayerResult `json:"players"`
	// TeamMode marks snapshots published from a team-mode session: the
	// responders' personal points are carried by team score entries, so
	// event-score aggregation zeroes them (see ZeroTeamAnswerScores).
	TeamMode bool `json:"teamMode,omitempty"`
}

// ZeroTeamAnswerScores removes team-mode points earned by responders from
// their personal rows. Individual (non-team) answers keep their points.
func (s *SimpleQuizPublishedSnapshot) ZeroTeamAnswerScores(answers []SimpleQuizAnswer, grades map[string]*SimpleQuizGrade) {
	if s == nil || !s.TeamMode {
		return
	}
	byPlayer := make(map[string]*SimpleQuizPlayerResult, len(s.Players))
	for i := range s.Players {
		byPlayer[s.Players[i].PlayerID] = &s.Players[i]
	}
	for _, answer := range answers {
		if answer.TeamID == "" {
			continue
		}
		grade, ok := grades[answer.ID]
		if !ok || grade == nil || grade.Verdict != SimpleQuizVerdictRight {
			continue
		}
		row, ok := byPlayer[answer.PlayerID]
		if !ok || answer.QuestionIndex < 0 || answer.QuestionIndex >= len(row.PerQuestion) {
			continue
		}
		row.PerQuestion[answer.QuestionIndex].PointsEarned = 0
	}
	for i := range s.Players {
		total := 0
		for _, per := range s.Players[i].PerQuestion {
			total += per.PointsEarned
		}
		s.Players[i].TotalScore = total
	}
}

type SimpleQuizSession struct {
	EventID            string                       `json:"eventId"`
	ModuleID           string                       `json:"moduleId"`
	Title              string                       `json:"title,omitempty"`
	Status             string                       `json:"status"`
	CurrentIndex       int                          `json:"currentIndex"`
	Questions          []SimpleQuizQuestionSnapshot `json:"questions"`
	Players            map[string]*SimpleQuizPlayer `json:"players"`
	Answers            []SimpleQuizAnswer           `json:"answers"`
	Grades             map[string]*SimpleQuizGrade  `json:"grades"`
	Revealed           map[int]bool                 `json:"revealed"`
	Published          *SimpleQuizPublishedSnapshot `json:"published,omitempty"`
	PublishedVer       int                          `json:"publishedVersion"`
	AllowReveal        bool                         `json:"allowReveal"`
	TeamSourceModuleID string                       `json:"teamSourceModuleId,omitempty"`
	TeamRoleID         string                       `json:"teamRoleId,omitempty"`
	AudioOutput        string                       `json:"audioOutput,omitempty"`
	AutoPlayAudio      bool                         `json:"autoPlayAudio,omitempty"`
	AutoAdvance        bool                         `json:"autoAdvance,omitempty"`
	AIJudgeEnabled     bool                         `json:"aiJudgeEnabled,omitempty"`
	AIJudgeMode        string                       `json:"aiJudgeMode,omitempty"`
	DeadlineUnix       int64                        `json:"deadlineUnix,omitempty"`
	QuestionOpenedAt   time.Time                    `json:"questionOpenedAt,omitempty"`
	PausedFrom         string                       `json:"pausedFrom,omitempty"`
	CreatedAt          time.Time                    `json:"createdAt"`
	UpdatedAt          time.Time                    `json:"updatedAt"`
}

func SnapshotSimpleQuizQuestion(q QuizQuestion) SimpleQuizQuestionSnapshot {
	points := q.ScoringConfig.MaxPoints
	var clips []AudioClip
	for _, c := range q.AudioClips {
		if len(clips) >= SimpleQuizMaxAudioClips {
			break
		}
		mediaID := strings.TrimSpace(c.MediaID)
		if mediaID == "" {
			continue
		}
		label := strings.TrimSpace(c.Label)
		if runes := []rune(label); len(runes) > SimpleQuizMaxAudioLabelLen {
			label = string(runes[:SimpleQuizMaxAudioLabelLen])
		}
		clips = append(clips, AudioClip{
			ID:      strings.TrimSpace(c.ID),
			MediaID: mediaID,
			Label:   label,
		})
	}
	return SimpleQuizQuestionSnapshot{
		ID:                q.ID,
		Text:              q.Text,
		ImageID:           q.ImageID,
		ImageAlt:          q.ImageAlt,
		AudioClips:        clips,
		Points:            points,
		TimeLimit:         q.TimeLimit,
		JudgeNotes:        q.JudgeNotes,
		CorrectAnswerText: q.CorrectAnswerText,
	}
}

type SimpleQuizGradingProgress struct {
	QuestionIndex int `json:"questionIndex"`
	Received      int `json:"received"`
	Graded        int `json:"graded"`
	Ungraded      int `json:"ungraded"`
	ReviewLater   int `json:"reviewLater"`
}

// TeamResults aggregates the published per-player rows into one row per
// team. A team's verdict/points for a question come from the answering
// responder's published row for that question, so responder handoffs merge
// into one team row. Known teams without answers still get a zero row;
// disabled known teams are listed only when they actually answered.
// Returns nil when there is nothing to show.
func (s *SimpleQuizPublishedSnapshot) TeamResults(answers []SimpleQuizAnswer, questionCount int, known []ActivityTeam) []SimpleQuizTeamResult {
	if s == nil {
		return nil
	}
	if questionCount <= 0 {
		for _, p := range s.Players {
			if len(p.PerQuestion) > questionCount {
				questionCount = len(p.PerQuestion)
			}
		}
	}
	byPlayer := make(map[string]*SimpleQuizPlayerResult, len(s.Players))
	for i := range s.Players {
		byPlayer[s.Players[i].PlayerID] = &s.Players[i]
	}
	rows := make(map[string]*SimpleQuizTeamResult)
	blankRow := func(teamID string) *SimpleQuizTeamResult {
		row, ok := rows[teamID]
		if ok {
			return row
		}
		row = &SimpleQuizTeamResult{
			TeamID:      teamID,
			PerQuestion: make([]SimpleQuizPerQuestionResult, questionCount),
		}
		for i := range row.PerQuestion {
			row.PerQuestion[i] = SimpleQuizPerQuestionResult{QuestionIndex: i, Verdict: SimpleQuizVerdictMissing}
		}
		rows[teamID] = row
		return row
	}
	for _, team := range known {
		if team.ID == "" || team.Disabled {
			continue
		}
		row := blankRow(team.ID)
		row.Nickname = team.Name
		row.Color = team.Color
	}
	for _, answer := range answers {
		if answer.TeamID == "" || answer.QuestionIndex < 0 {
			continue
		}
		row := blankRow(answer.TeamID)
		if answer.QuestionIndex >= len(row.PerQuestion) {
			continue
		}
		playerRow, ok := byPlayer[answer.PlayerID]
		if !ok || answer.QuestionIndex >= len(playerRow.PerQuestion) {
			continue
		}
		row.PerQuestion[answer.QuestionIndex] = playerRow.PerQuestion[answer.QuestionIndex]
	}
	if len(rows) == 0 {
		return nil
	}
	out := make([]SimpleQuizTeamResult, 0, len(rows))
	for _, row := range rows {
		total := 0
		for _, per := range row.PerQuestion {
			total += per.PointsEarned
		}
		row.TotalScore = total
		out = append(out, *row)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].TotalScore > out[i].TotalScore ||
				(out[j].TotalScore == out[i].TotalScore && out[j].Nickname < out[i].Nickname) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func (s *SimpleQuizSession) ComputeWorkingResults() []SimpleQuizPlayerResult {
	byPlayer := make(map[string]*SimpleQuizPlayerResult)
	for _, p := range s.Players {
		byPlayer[p.ID] = &SimpleQuizPlayerResult{
			PlayerID:      p.ID,
			ParticipantID: p.ParticipantID,
			Nickname:      p.Nickname,
			PerQuestion:   make([]SimpleQuizPerQuestionResult, len(s.Questions)),
		}
		for i := range s.Questions {
			byPlayer[p.ID].PerQuestion[i] = SimpleQuizPerQuestionResult{
				QuestionIndex: i,
				Verdict:       SimpleQuizVerdictMissing,
			}
		}
	}
	answerByKey := make(map[string]*SimpleQuizAnswer)
	for i := range s.Answers {
		a := &s.Answers[i]
		answerByKey[a.PlayerID+"/"+itoa(a.QuestionIndex)] = a
	}
	for pid, row := range byPlayer {
		total := 0
		for qi, q := range s.Questions {
			key := pid + "/" + itoa(qi)
			ans, ok := answerByKey[key]
			if !ok || ans == nil {
				row.PerQuestion[qi] = SimpleQuizPerQuestionResult{QuestionIndex: qi, Verdict: SimpleQuizVerdictMissing}
				continue
			}
			g, ok := s.Grades[ans.ID]
			if !ok || g.Verdict == "" || g.Verdict == SimpleQuizVerdictReviewLater {
				row.PerQuestion[qi] = SimpleQuizPerQuestionResult{QuestionIndex: qi, Verdict: SimpleQuizVerdictReviewLater}
				continue
			}
			if g.Verdict == SimpleQuizVerdictRight {
				row.PerQuestion[qi] = SimpleQuizPerQuestionResult{QuestionIndex: qi, Verdict: SimpleQuizVerdictRight, PointsEarned: q.Points}
				total += q.Points
			} else {
				row.PerQuestion[qi] = SimpleQuizPerQuestionResult{QuestionIndex: qi, Verdict: SimpleQuizVerdictWrong}
			}
		}
		row.TotalScore = total
	}
	out := make([]SimpleQuizPlayerResult, 0, len(byPlayer))
	for _, r := range byPlayer {
		out = append(out, *r)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].TotalScore > out[i].TotalScore ||
				(out[j].TotalScore == out[i].TotalScore && out[j].Nickname < out[i].Nickname) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func (s *SimpleQuizSession) GradingComplete() bool {
	for _, a := range s.Answers {
		g, ok := s.Grades[a.ID]
		if !ok {
			return false
		}
		if g.Verdict != SimpleQuizVerdictRight && g.Verdict != SimpleQuizVerdictWrong {
			return false
		}
	}
	return true
}

func (s *SimpleQuizSession) ProgressFor(questionIndex int) SimpleQuizGradingProgress {
	p := SimpleQuizGradingProgress{QuestionIndex: questionIndex}
	for _, a := range s.Answers {
		if a.QuestionIndex != questionIndex {
			continue
		}
		p.Received++
		g, ok := s.Grades[a.ID]
		if !ok {
			p.Ungraded++
			continue
		}
		switch g.Verdict {
		case SimpleQuizVerdictRight, SimpleQuizVerdictWrong:
			p.Graded++
		case SimpleQuizVerdictReviewLater:
			p.ReviewLater++
			p.Ungraded++
		default:
			p.Ungraded++
		}
	}
	return p
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
