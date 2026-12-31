package handlers

import (
	"cmp"
	"slices"
	"strings"

	"github.com/user/go-expo-sample/backend/models"
)

func simpleQuizCurrentPublicQuestion(s *models.SimpleQuizSession, includeAudioClips bool) map[string]any {
	if s.Status != models.SimpleQuizStateQuestionOpen && s.Status != models.SimpleQuizStateAnswersLocked {
		return nil
	}
	if s.CurrentIndex < 0 || s.CurrentIndex >= len(s.Questions) {
		return nil
	}
	q := s.Questions[s.CurrentIndex]
	cq := map[string]any{
		"text": q.Text, "imageId": q.ImageID, "imageAlt": q.ImageAlt,
		"points": q.Points, "timeLimit": q.TimeLimit,
		"revealed":   s.Revealed[s.CurrentIndex],
		"hasAudio":   len(q.AudioClips) > 0,
		"audioCount": len(q.AudioClips),
	}
	if includeAudioClips && len(q.AudioClips) > 0 {
		cq["audioClips"] = q.AudioClips
	}
	if s.AllowReveal && s.Revealed[s.CurrentIndex] && strings.TrimSpace(q.CorrectAnswerText) != "" {
		cq["correctAnswer"] = q.CorrectAnswerText
	}
	return cq
}

func publicSimpleQuizState(s *models.SimpleQuizSession, view, playerID string) map[string]any {
	if s == nil {
		return map[string]any{"status": "inactive"}
	}
	answered := 0
	for _, a := range s.Answers {
		if a.QuestionIndex == s.CurrentIndex {
			answered++
		}
	}
	audioOutput := s.AudioOutput
	if audioOutput == "" {
		audioOutput = "projector"
	}
	base := map[string]any{
		"eventId":            s.EventID,
		"moduleId":           s.ModuleID,
		"title":              s.Title,
		"status":             s.Status,
		"currentIndex":       s.CurrentIndex,
		"total":              len(s.Questions),
		"players":            len(s.Players),
		"answeredCount":      answered,
		"revealed":           s.Revealed,
		"deadlineUnix":       s.DeadlineUnix,
		"allowReveal":        s.AllowReveal,
		"audioOutput":        audioOutput,
		"autoPlayAudio":      s.AutoPlayAudio,
		"autoAdvance":        s.AutoAdvance,
		"teamSourceModuleId": s.TeamSourceModuleID,
		"teamRoleId":         s.TeamRoleID,
		"publishedVersion":   s.PublishedVer,
		"published":          s.Published,
		"updatedAt":          s.UpdatedAt,
	}
	progress := make([]models.SimpleQuizGradingProgress, 0, len(s.Questions))
	for i := range s.Questions {
		progress = append(progress, s.ProgressFor(i))
	}
	base["progress"] = progress

	switch view {
	case "host":
		qs := make([]map[string]any, 0, len(s.Questions))
		for i, q := range s.Questions {
			item := map[string]any{
				"id": i, "questionId": q.ID, "text": q.Text,
				"imageId": q.ImageID, "imageAlt": q.ImageAlt,
				"audioClips": q.AudioClips,
				"hasAudio":   len(q.AudioClips) > 0,
				"points":     q.Points, "timeLimit": q.TimeLimit,
				"hasCorrectAnswer": strings.TrimSpace(q.CorrectAnswerText) != "",
				"revealed":         s.Revealed[i],
			}
			if s.AllowReveal && s.Revealed[i] && strings.TrimSpace(q.CorrectAnswerText) != "" {
				item["correctAnswer"] = q.CorrectAnswerText
			}
			qs = append(qs, item)
		}
		base["questions"] = qs
		names := make([]map[string]any, 0, len(s.Players))
		for _, p := range s.Players {
			names = append(names, map[string]any{"playerId": p.ID, "nickname": p.Nickname, "participantId": p.ParticipantID})
		}
		slices.SortFunc(names, func(a, b map[string]any) int {
			na, _ := a["nickname"].(string)
			nb, _ := b["nickname"].(string)
			if c := cmp.Compare(strings.ToLower(na), strings.ToLower(nb)); c != 0 {
				return c
			}
			pa, _ := a["playerId"].(string)
			pb, _ := b["playerId"].(string)
			return cmp.Compare(pa, pb)
		})
		base["playerList"] = names
		base["gradingComplete"] = s.GradingComplete()
		base["working"] = s.ComputeWorkingResults()
		base["aiJudgeEnabled"] = s.AIJudgeEnabled
		base["aiJudgeMode"] = s.AIJudgeMode
		return base
	case "player":
		if cur := simpleQuizCurrentPublicQuestion(s, false); cur != nil {
			base["question"] = cur
		} else {
			base["question"] = nil
		}
		if playerID != "" {
			submitted := false
			for _, a := range s.Answers {
				if a.PlayerID == playerID && a.QuestionIndex == s.CurrentIndex {
					submitted = true
					break
				}
			}
			base["submitted"] = submitted
		}
		return base
	default:
		if cur := simpleQuizCurrentPublicQuestion(s, true); cur != nil {
			base["question"] = cur
		} else {
			base["question"] = nil
		}
		return base
	}
}
