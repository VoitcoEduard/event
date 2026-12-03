package oddoneout

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/user/go-expo-sample/backend/mljudge"
	"github.com/user/go-expo-sample/backend/soloengine"
)

const maxReasonRunes = 220

// JudgeBackend abstracts Tier 1 and Tier 2 AI evaluation calls.
type JudgeBackend interface {
	Enabled() bool
	EvaluateDecision(ctx context.Context, req DecisionRequest) (*DecisionAPIResponse, error)
	EscalateReasoning(ctx context.Context, req EscalationRequest) (*EscalationResult, error)
}

// JudgeResult is the normalized output of either AI or fallback evaluation.
type JudgeResult struct {
	Verdict              string
	Feedback             string
	RejectCode           string
	IsNovelPattern       bool
	JudgeTier            string
	MatchedSolutionIndex int
	NovelRefs            []string
}

type fallbackOptionInternal struct {
	text          string
	solutionIndex int // -1 for distractor, >= 0 for Puzzle.ValidSolutions index
}

// HybridJudge combines a tiered cache (memory + optional Postgres) with Tier 1 Decisions and Tier 2 Interactions.
type HybridJudge struct {
	backend JudgeBackend
	cache   *mljudge.TieredCache
}

// NewHybridJudge constructs a HybridJudge with an in-memory cache.
func NewHybridJudge(backend JudgeBackend) *HybridJudge {
	return NewHybridJudgeWithCache(backend, mljudge.NewTieredCache(nil))
}

// NewHybridJudgeWithCache constructs a HybridJudge backed by the given TieredCache.
func NewHybridJudgeWithCache(backend JudgeBackend, cache *mljudge.TieredCache) *HybridJudge {
	if cache == nil {
		cache = mljudge.NewTieredCache(nil)
	}
	return &HybridJudge{
		backend: backend,
		cache:   cache,
	}
}

// Enabled reports whether the underlying AI judge backend is enabled.
func (j *HybridJudge) Enabled() bool {
	return j != nil && j.backend != nil && j.backend.Enabled()
}

// SanitizeReason trims whitespace and enforces non-empty and max 220 rune limits.
func SanitizeReason(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("%w: reasonText is required", ErrInvalidInput)
	}
	if utf8.RuneCountInString(trimmed) > maxReasonRunes {
		return "", fmt.Errorf("%w: reasonText exceeds %d characters", ErrInvalidInput, maxReasonRunes)
	}
	return trimmed, nil
}

// Evaluate runs the 2-tier AI judge for an open_reason puzzle where the player picked a valid oddIndex.
func (j *HybridJudge) Evaluate(ctx context.Context, puzzle Puzzle, originalOddIndex int, reasonText string, lang string) (JudgeResult, error) {
	if !j.Enabled() {
		return JudgeResult{}, fmt.Errorf("AI judge is disabled")
	}
	cleaned, err := SanitizeReason(reasonText)
	if err != nil {
		return JudgeResult{}, err
	}

	normInput := mljudge.NormalizeText(cleaned)
	cacheKey := "odd-one-out|" + puzzle.ID + "|" + strconv.Itoa(originalOddIndex) + "|" + normInput
	if cached, ok := j.cache.Get(ctx, cacheKey); ok {
		return JudgeResult{
			Verdict:              cached.Verdict,
			Feedback:             cached.Feedback,
			IsNovelPattern:       cached.IsNovel,
			JudgeTier:            "cache",
			MatchedSolutionIndex: cached.MatchedIndex,
			NovelRefs:            cached.Refs,
		}, nil
	}

	chosenItem, otherItems := splitItems(puzzle.Items, originalOddIndex)

	decResp, err := j.backend.EvaluateDecision(ctx, DecisionRequest{
		Puzzle:           puzzle,
		OriginalOddIndex: originalOddIndex,
		ChosenItem:       chosenItem,
		OtherItems:       otherItems,
		ReasonText:       cleaned,
		Lang:             lang,
	})
	if err != nil {
		return JudgeResult{}, fmt.Errorf("tier 1 decision evaluation: %w", err)
	}

	result, shouldCache := j.applyDecisionThresholds(ctx, puzzle, originalOddIndex, chosenItem, otherItems, cleaned, lang, decResp)
	if shouldCache {
		providerName := "gemini"
		if named, ok := j.backend.(interface{ ProviderName() string }); ok {
			providerName = named.ProviderName()
		}
		j.cache.Put(ctx, mljudge.CacheEntry{
			CacheKey:     cacheKey,
			GameSlug:     "odd-one-out",
			ItemID:       puzzle.ID,
			Lang:         lang,
			NormInput:    normInput,
			Provider:     providerName,
			JudgeTier:    result.JudgeTier,
			Verdict:      result.Verdict,
			MatchedIndex: result.MatchedSolutionIndex,
			IsNovel:      result.IsNovelPattern,
			IsInjection:  result.RejectCode == "manipulation",
			Feedback:     result.Feedback,
			Refs:         result.NovelRefs,
		})
	}
	return result, nil
}

func (j *HybridJudge) applyDecisionThresholds(
	ctx context.Context,
	puzzle Puzzle,
	originalOddIndex int,
	chosenItem string,
	otherItems [2]string,
	cleanedReason string,
	lang string,
	dec *DecisionAPIResponse,
) (JudgeResult, bool) {
	// 1. Prompt injection / manipulation check.
	if dec.IsPromptInjection.Noul >= 0.70 {
		return JudgeResult{
			Verdict:              "incorrect",
			Feedback:             localizedMsg(lang, "manipulation"),
			RejectCode:           "manipulation",
			JudgeTier:            "decision_api",
			MatchedSolutionIndex: -1,
		}, true
	}

	// 2. Superficial / non-substantive check.
	if dec.IsSubstantive.Noul < 0.45 {
		return JudgeResult{
			Verdict:              "incorrect",
			Feedback:             localizedMsg(lang, "superficial"),
			RejectCode:           "superficial",
			JudgeTier:            "decision_api",
			MatchedSolutionIndex: -1,
		}, true
	}

	// 3. High-confidence match to a known valid solution for this oddIndex.
	if dec.MatchedSolution.Choice != "" &&
		dec.MatchedSolution.Choice != "other" &&
		dec.MatchedSolution.Confidence >= 0.70 &&
		dec.IsValidPattern.Noul >= 0.65 {
		if solIdx, ok := parseSolChoice(dec.MatchedSolution.Choice); ok &&
			solIdx >= 0 && solIdx < len(puzzle.ValidSolutions) &&
			puzzle.ValidSolutions[solIdx].OddIndex == originalOddIndex {
			sol := puzzle.ValidSolutions[solIdx]
			return JudgeResult{
				Verdict:              "correct",
				Feedback:             sol.Explanation,
				JudgeTier:            "decision_api",
				MatchedSolutionIndex: solIdx,
			}, true
		}
	}

	// 4. Clear invalid pattern with low quality.
	if dec.IsValidPattern.Noul <= 0.25 && dec.Quality.Score < 1.2 {
		return JudgeResult{
			Verdict:              "incorrect",
			Feedback:             localizedMsg(lang, "wrong_reason"),
			RejectCode:           "wrong_reason",
			JudgeTier:            "decision_api",
			MatchedSolutionIndex: -1,
		}, true
	}

	// 5. Borderline or novel ("other" with >= 0.35 valid pattern) -> Tier 2 escalation.
	esc, err := j.backend.EscalateReasoning(ctx, EscalationRequest{
		Puzzle:           puzzle,
		OriginalOddIndex: originalOddIndex,
		ChosenItem:       chosenItem,
		OtherItems:       otherItems,
		ReasonText:       cleanedReason,
		Lang:             lang,
	})
	if err == nil && esc != nil {
		rejectCode := ""
		if esc.Verdict == "incorrect" {
			rejectCode = "wrong_reason"
		}
		return JudgeResult{
			Verdict:              esc.Verdict,
			Feedback:             esc.Feedback,
			RejectCode:           rejectCode,
			IsNovelPattern:       esc.IsNovelPattern,
			JudgeTier:            "interactions_api",
			MatchedSolutionIndex: -1,
			NovelRefs:            esc.Refs,
		}, true
	}

	// Graceful Tier 1 fallback when Tier 2 fails (do not cache transient Tier 2 failure).
	if dec.IsValidPattern.Noul >= 0.75 && dec.Quality.Score >= 2.2 {
		return JudgeResult{
			Verdict:              "correct",
			Feedback:             localizedMsg(lang, "tier1_correct"),
			JudgeTier:            "decision_api",
			MatchedSolutionIndex: -1,
		}, false
	}
	if dec.IsValidPattern.Noul >= 0.55 && dec.Quality.Score >= 1.6 {
		return JudgeResult{
			Verdict:              "partial",
			Feedback:             localizedMsg(lang, "tier1_partial"),
			JudgeTier:            "decision_api",
			MatchedSolutionIndex: -1,
		}, false
	}
	return JudgeResult{
		Verdict:              "incorrect",
		Feedback:             localizedMsg(lang, "wrong_reason"),
		RejectCode:           "wrong_reason",
		JudgeTier:            "decision_api",
		MatchedSolutionIndex: -1,
	}, false
}

// EvaluateFallback evaluates an open_reason round without AI using either multiple-choice reason selection or keyword matching.
func (j *HybridJudge) EvaluateFallback(
	puzzle Puzzle,
	originalOddIndex int,
	selectedReasonIndex *int,
	reasonText string,
	fallbackOptions []fallbackOptionInternal,
	lang string,
) (JudgeResult, error) {
	if selectedReasonIndex != nil {
		idx := *selectedReasonIndex
		if idx < 0 || idx >= len(fallbackOptions) {
			return JudgeResult{}, fmt.Errorf("%w: selectedReasonIndex out of range", ErrInvalidInput)
		}
		opt := fallbackOptions[idx]
		if opt.solutionIndex >= 0 && opt.solutionIndex < len(puzzle.ValidSolutions) {
			sol := puzzle.ValidSolutions[opt.solutionIndex]
			if sol.OddIndex == originalOddIndex {
				return JudgeResult{
					Verdict:              "correct",
					Feedback:             sol.Explanation,
					JudgeTier:            "fallback_choice",
					MatchedSolutionIndex: opt.solutionIndex,
				}, nil
			}
		}
		return JudgeResult{
			Verdict:              "incorrect",
			Feedback:             localizedMsg(lang, "wrong_reason"),
			RejectCode:           "wrong_reason",
			JudgeTier:            "fallback_choice",
			MatchedSolutionIndex: -1,
		}, nil
	}

	cleaned, err := SanitizeReason(reasonText)
	if err != nil {
		return JudgeResult{}, err
	}

	normInput := mljudge.NormalizeText(cleaned)
	bestIdx := -1
	bestHits := 0
	for i, sol := range puzzle.ValidSolutions {
		if sol.OddIndex != originalOddIndex {
			continue
		}
		hits := 0
		for _, kw := range sol.Keywords {
			normKW := mljudge.NormalizeText(kw)
			if normKW != "" && strings.Contains(normInput, normKW) {
				hits++
			}
		}
		if hits > bestHits {
			bestHits = hits
			bestIdx = i
		}
	}

	if bestIdx >= 0 && bestHits >= 2 {
		return JudgeResult{
			Verdict:              "correct",
			Feedback:             puzzle.ValidSolutions[bestIdx].Explanation,
			JudgeTier:            "fallback_keyword",
			MatchedSolutionIndex: bestIdx,
		}, nil
	}
	if bestIdx >= 0 && bestHits == 1 {
		return JudgeResult{
			Verdict:              "partial",
			Feedback:             puzzle.ValidSolutions[bestIdx].Explanation,
			JudgeTier:            "fallback_keyword",
			MatchedSolutionIndex: bestIdx,
		}, nil
	}

	return JudgeResult{
		Verdict:              "incorrect",
		Feedback:             localizedMsg(lang, "wrong_reason"),
		RejectCode:           "wrong_reason",
		JudgeTier:            "fallback_keyword",
		MatchedSolutionIndex: -1,
	}, nil
}

func parseSolChoice(choice string) (int, bool) {
	if !strings.HasPrefix(choice, "sol_") {
		return -1, false
	}
	idx, err := strconv.Atoi(strings.TrimPrefix(choice, "sol_"))
	if err != nil {
		return -1, false
	}
	return idx, true
}

func splitItems(items [3]string, oddIndex int) (string, [2]string) {
	var others [2]string
	pos := 0
	for i, item := range items {
		if i == oddIndex {
			continue
		}
		others[pos] = item
		pos++
	}
	return items[oddIndex], others
}

var oddOneOutMessages = soloengine.LocalizedMessages{
	"en": {
		"manipulation":  "Please provide a genuine biblical explanation rather than instructions.",
		"superficial":   "Your explanation is too brief or vague—name the specific biblical connection.",
		"wrong_reason":  "That reasoning does not accurately separate this item from the other two.",
		"tier1_correct": "Accurate biblical distinction!",
		"tier1_partial": "Partially accurate biblical connection.",
		"wrong_pick":    "That item shares the common biblical thread with one of the others.",
		"timeout":       "Time ran out before an answer was submitted.",
		"novel_pattern": "Novel pattern",
	},
	"ru": {
		"manipulation":  "Пожалуйста, укажите библейское объяснение, а не посторонние инструкции.",
		"superficial":   "Объяснение слишком общее — укажите конкретную библейскую связь.",
		"wrong_reason":  "Это объяснение неточно отделяет выбранный вариант от двух остальных.",
		"tier1_correct": "Верное библейское различие!",
		"tier1_partial": "Частично верная библейская связь.",
		"wrong_pick":    "Этот вариант связан общим библейским признаком с другим.",
		"timeout":       "Время вышло до отправки ответа.",
		"novel_pattern": "Новый признак",
	},
	"ro": {
		"manipulation":  "Te rugăm să oferi o explicație biblică autentică, nu instrucțiuni.",
		"superficial":   "Explicația este prea vagă — precizează legătura biblică concretă.",
		"wrong_reason":  "Acest motiv nu separă corect elementul ales de celelalte două.",
		"tier1_correct": "Distincție biblică corectă!",
		"tier1_partial": "Legătură biblică parțial corectă.",
		"wrong_pick":    "Acest element împarte trăsura biblică comună cu altul.",
		"timeout":       "Timpul a expirat înainte de trimiterea răspunsului.",
		"novel_pattern": "Tipar nou",
	},
}

func localizedMsg(lang, key string) string {
	return oddOneOutMessages.Lookup(lang, key)
}
