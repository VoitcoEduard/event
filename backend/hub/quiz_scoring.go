package hub

import (
	"time"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/scoring"
)

func scoreQuizAnswer(q models.QuizQuestion, data map[string]interface{}, window models.QuestionWindow, now time.Time, streak int, aspect float64) (int, []int, float64, []models.PlayerGuess, bool) {
	return scoring.ScoreQuizAnswer(q, data, window, now, streak, aspect)
}
