package models

import (
	"testing"
	"time"
)

func TestSimpleQuizWorkingResults(t *testing.T) {
	s := &SimpleQuizSession{
		Questions: []SimpleQuizQuestionSnapshot{
			{ID: "q1", Text: "Capital?", Points: 100},
			{ID: "q2", Text: "2+2?", Points: 50},
		},
		Players: map[string]*SimpleQuizPlayer{
			"p1": {ID: "p1", Nickname: "Ana"},
			"p2": {ID: "p2", Nickname: "Bob"},
		},
		Answers: []SimpleQuizAnswer{
			{ID: "a1", PlayerID: "p1", QuestionIndex: 0, Text: "Paris"},
			{ID: "a2", PlayerID: "p2", QuestionIndex: 0, Text: "London"},
			{ID: "a3", PlayerID: "p1", QuestionIndex: 1, Text: "4"},
		},
		Grades: map[string]*SimpleQuizGrade{
			"a1": {AnswerID: "a1", Verdict: SimpleQuizVerdictRight, UpdatedAt: time.Now()},
			"a2": {AnswerID: "a2", Verdict: SimpleQuizVerdictWrong, UpdatedAt: time.Now()},
			"a3": {AnswerID: "a3", Verdict: SimpleQuizVerdictReviewLater, UpdatedAt: time.Now()},
		},
		Revealed: map[int]bool{},
	}
	if s.GradingComplete() {
		t.Fatal("review_later must block publication")
	}
	rows := s.ComputeWorkingResults()
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	var ana, bob *SimpleQuizPlayerResult
	for i := range rows {
		if rows[i].PlayerID == "p1" {
			ana = &rows[i]
		}
		if rows[i].PlayerID == "p2" {
			bob = &rows[i]
		}
	}
	if ana == nil || bob == nil {
		t.Fatal("missing rows")
	}
	if ana.TotalScore != 100 {
		t.Fatalf("ana total = %d, want 100", ana.TotalScore)
	}
	if ana.PerQuestion[1].Verdict != SimpleQuizVerdictReviewLater {
		t.Fatalf("ana Q2 = %s, want review_later", ana.PerQuestion[1].Verdict)
	}
	if bob.PerQuestion[1].Verdict != SimpleQuizVerdictMissing {
		t.Fatalf("bob Q2 = %s, want missing", bob.PerQuestion[1].Verdict)
	}
	p := s.ProgressFor(0)
	if p.Received != 2 || p.Graded != 2 || p.ReviewLater != 0 {
		t.Fatalf("Q1 progress = %+v", p)
	}
	p1 := s.ProgressFor(1)
	if p1.Received != 1 || p1.Graded != 0 || p1.ReviewLater != 1 {
		t.Fatalf("Q2 progress = %+v", p1)
	}
	s.Grades["a3"].Verdict = SimpleQuizVerdictRight
	if !s.GradingComplete() {
		t.Fatal("expected grading complete")
	}
	rows = s.ComputeWorkingResults()
	for i := range rows {
		if rows[i].PlayerID == "p1" && rows[i].TotalScore != 150 {
			t.Fatalf("ana total after finalize = %d, want 150", rows[i].TotalScore)
		}
	}
	if rows[0].PlayerID != "p1" {
		t.Fatalf("leaderboard order wrong: %+v", rows)
	}
}

func TestSnapshotSimpleQuizQuestion(t *testing.T) {
	q := QuizQuestion{
		ID: "q1", Type: QuestionTypeSimpleText, Text: "Q?",
		TimeLimit: 30, JudgeNotes: "note", CorrectAnswerText: "ans",
		ScoringConfig: ScoringConfig{MaxPoints: 75},
	}
	snap := SnapshotSimpleQuizQuestion(q)
	if snap.Points != 75 || snap.TimeLimit != 30 || snap.JudgeNotes != "note" || snap.CorrectAnswerText != "ans" {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestPublishedSnapshotZeroTeamAnswerScores(t *testing.T) {
	snap := &SimpleQuizPublishedSnapshot{
		TeamMode: true,
		Players: []SimpleQuizPlayerResult{
			{PlayerID: "anna", TotalScore: 15, PerQuestion: []SimpleQuizPerQuestionResult{{QuestionIndex: 0, PointsEarned: 10}, {QuestionIndex: 1, PointsEarned: 5}}},
			{PlayerID: "eve", TotalScore: 5, PerQuestion: []SimpleQuizPerQuestionResult{{QuestionIndex: 0}, {QuestionIndex: 1, PointsEarned: 5}}},
		},
	}
	answers := []SimpleQuizAnswer{
		{ID: "a1", PlayerID: "anna", QuestionIndex: 0, TeamID: "blue"},
		{ID: "a2", PlayerID: "anna", QuestionIndex: 1, TeamID: "blue"},
		{ID: "a3", PlayerID: "eve", QuestionIndex: 1},
	}
	grades := map[string]*SimpleQuizGrade{
		"a1": {Verdict: SimpleQuizVerdictRight},
		"a2": {Verdict: SimpleQuizVerdictRight},
		"a3": {Verdict: SimpleQuizVerdictRight},
	}
	snap.ZeroTeamAnswerScores(answers, grades)
	if snap.Players[0].TotalScore != 0 {
		t.Fatalf("responder total = %d, want 0", snap.Players[0].TotalScore)
	}
	if snap.Players[1].TotalScore != 5 {
		t.Fatalf("individual player total = %d, want 5 (untouched)", snap.Players[1].TotalScore)
	}
	snap.TeamMode = false
	snap.Players[0].TotalScore = 15
	snap.Players[0].PerQuestion[0].PointsEarned = 10
	snap.ZeroTeamAnswerScores(answers, grades)
	if snap.Players[0].TotalScore != 15 {
		t.Fatalf("non-team-mode snapshot modified: %+v", snap.Players[0])
	}
}

func TestPublishedSnapshotTeamResults(t *testing.T) {
	snap := &SimpleQuizPublishedSnapshot{
		TeamMode: true,
		Players: []SimpleQuizPlayerResult{
			{PlayerID: "anna", Nickname: "Anna", TotalScore: 15, PerQuestion: []SimpleQuizPerQuestionResult{
				{QuestionIndex: 0, Verdict: SimpleQuizVerdictRight, PointsEarned: 10},
				{QuestionIndex: 1, Verdict: SimpleQuizVerdictWrong},
				{QuestionIndex: 2, Verdict: SimpleQuizVerdictMissing},
			}},
			{PlayerID: "bob", Nickname: "Bob", TotalScore: 5, PerQuestion: []SimpleQuizPerQuestionResult{
				{QuestionIndex: 0, Verdict: SimpleQuizVerdictMissing},
				{QuestionIndex: 1, Verdict: SimpleQuizVerdictMissing},
				{QuestionIndex: 2, Verdict: SimpleQuizVerdictRight, PointsEarned: 5},
			}},
			{PlayerID: "eve", Nickname: "Eve", TotalScore: 7, PerQuestion: []SimpleQuizPerQuestionResult{
				{QuestionIndex: 0, Verdict: SimpleQuizVerdictMissing},
				{QuestionIndex: 1, Verdict: SimpleQuizVerdictRight, PointsEarned: 7},
				{QuestionIndex: 2, Verdict: SimpleQuizVerdictMissing},
			}},
		},
	}
	answers := []SimpleQuizAnswer{
		{ID: "a1", PlayerID: "anna", QuestionIndex: 0, TeamID: "blue"},
		{ID: "a2", PlayerID: "anna", QuestionIndex: 1, TeamID: "blue"},
		// Responder handoff: bob answers Q3 for the same team.
		{ID: "a3", PlayerID: "bob", QuestionIndex: 2, TeamID: "blue"},
		{ID: "a4", PlayerID: "eve", QuestionIndex: 1, TeamID: "red"},
		// Individual answer in a team-mode session has no team attribution.
		{ID: "a5", PlayerID: "eve", QuestionIndex: 0},
	}
	known := []ActivityTeam{
		{ID: "blue", Name: "Blue Team", Color: "#3B82F6"},
		{ID: "red", Name: "Red Team", Color: "#EF4444"},
		{ID: "green", Name: "Green Team"},
		{ID: "old", Name: "Old Team", Disabled: true},
	}

	rows := snap.TeamResults(answers, 3, known)
	if len(rows) != 3 {
		t.Fatalf("rows = %+v, want 3 (blue, red, green; disabled excluded)", rows)
	}
	blue := rows[0]
	if blue.TeamID != "blue" || blue.Nickname != "Blue Team" || blue.Color != "#3B82F6" || blue.TotalScore != 15 {
		t.Fatalf("blue row = %+v, want Blue Team 15pts", blue)
	}
	if len(blue.PerQuestion) != 3 || blue.PerQuestion[0].Verdict != SimpleQuizVerdictRight || blue.PerQuestion[0].PointsEarned != 10 ||
		blue.PerQuestion[1].Verdict != SimpleQuizVerdictWrong || blue.PerQuestion[2].Verdict != SimpleQuizVerdictRight || blue.PerQuestion[2].PointsEarned != 5 {
		t.Fatalf("blue perQuestion = %+v", blue.PerQuestion)
	}
	if rows[1].TeamID != "red" || rows[1].TotalScore != 7 || rows[1].PerQuestion[0].Verdict != SimpleQuizVerdictMissing {
		t.Fatalf("red row = %+v, want Red Team 7pts with Q1 missing", rows[1])
	}
	if rows[2].TeamID != "green" || rows[2].TotalScore != 0 || rows[2].PerQuestion[0].Verdict != SimpleQuizVerdictMissing {
		t.Fatalf("green row = %+v, want zero-answer team listed with 0pts", rows[2])
	}
	if got := snap.TeamResults(nil, 0, nil); got != nil {
		t.Fatalf("no answers/known teams = %+v, want nil", got)
	}
	var nilSnap *SimpleQuizPublishedSnapshot
	if got := nilSnap.TeamResults(answers, 3, known); got != nil {
		t.Fatalf("nil snapshot = %+v, want nil", got)
	}
}
