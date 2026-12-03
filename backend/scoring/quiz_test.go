package scoring

import (
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

func TestEffectiveTimeLimit(t *testing.T) {
	if got := EffectiveTimeLimit(models.QuizQuestion{TimeLimit: 0}); got != DefaultQuestionTimeLimit {
		t.Fatalf("TimeLimit 0 -> %d, want %d", got, DefaultQuestionTimeLimit)
	}
	if got := EffectiveTimeLimit(models.QuizQuestion{TimeLimit: -5}); got != DefaultQuestionTimeLimit {
		t.Fatalf("TimeLimit -5 -> %d, want %d", got, DefaultQuestionTimeLimit)
	}
	if got := EffectiveTimeLimit(models.QuizQuestion{TimeLimit: 30}); got != 30 {
		t.Fatalf("TimeLimit 30 -> %d, want 30", got)
	}
}

func TestScoreQuizAnswerTimedAndUntimed(t *testing.T) {
	now := time.Unix(100, 0)
	window := models.QuestionWindow{StartTime: 90, EndTime: 110}
	q := models.QuizQuestion{
		Type:         models.QuestionTypeClassic,
		Answers:      []string{"A", "B"},
		CorrectIndex: 1,
		TimeLimit:    20,
		ScoringConfig: models.ScoringConfig{
			MaxPoints: 100,
		},
	}
	ans := map[string]interface{}{"answerIndex": float64(1)}

	// Timed: 10s out of 20s -> 100 - 10*(75/20) = 62.5 -> 62 + 0 streak
	timedScore, _, _, _, valid := ScoreQuizAnswer(q, ans, window, now, 0, 1)
	if !valid || timedScore != 62 {
		t.Fatalf("timed score=%d valid=%v, want 62 true", timedScore, valid)
	}

	// Untimed: full 100 + streak bonus (streak=2 -> 2 * (100/10) = 20 -> 120)
	untimedScore, _, _, _, valid := ScoreQuizAnswerWithOptions(q, ans, window, now, 2, 1, QuizScoreOptions{Untimed: true})
	if !valid || untimedScore != 120 {
		t.Fatalf("untimed score=%d valid=%v, want 120 true", untimedScore, valid)
	}

	// Untimed wrong answer still gets 0
	wrongAns := map[string]interface{}{"answerIndex": float64(0)}
	wrongScore, _, _, _, valid := ScoreQuizAnswerWithOptions(q, wrongAns, window, now, 5, 1, QuizScoreOptions{Untimed: true})
	if !valid || wrongScore != 0 {
		t.Fatalf("untimed wrong score=%d valid=%v, want 0 true", wrongScore, valid)
	}
}

func TestScoreQuizAnswerWrongPictures(t *testing.T) {
	q := models.QuizQuestion{
		Type: models.QuestionTypeWrongPictures,
		WrongPictureConfig: &models.WrongPictureConfig{
			MaxPoints: 101,
			Targets:   []models.WrongPictureTarget{{ID: "target", XPercent: 50, YPercent: 50, Radius: 5}},
		},
	}
	answer := map[string]interface{}{"guesses": []interface{}{map[string]interface{}{
		"xPercent": float64(50), "yPercent": float64(58), "targetId": "forged", "isCorrect": true,
	}}}
	window := models.QuestionWindow{StartTime: 1}
	score, _, _, guesses, valid := ScoreQuizAnswer(q, answer, window, time.Unix(2, 0), 0, 2)
	if !valid || score != 101 || guesses[0].TargetID != "target" {
		t.Fatalf("trusted aspect score=%d guesses=%+v valid=%v", score, guesses, valid)
	}
}
