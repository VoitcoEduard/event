package continueverse

import (
	"context"
	"fmt"
	"strings"

	"github.com/user/go-expo-sample/backend/mljudge"
	"github.com/user/go-expo-sample/backend/soloengine"
)

// ChoiceAnswer represents a choice question response from the Decisions API.
type ChoiceAnswer = mljudge.ChoiceAnswer

// NoulAnswer represents a yes/no likelihood question response from the Decisions API.
type NoulAnswer = mljudge.NoulAnswer

// DecisionAPIResponse holds the parsed answers from the Decisions API.
type DecisionAPIResponse struct {
	Verdict           ChoiceAnswer `json:"verdict"`
	IsAccurateMeaning NoulAnswer   `json:"is_accurate_meaning"`
	IsPromptInjection NoulAnswer   `json:"is_prompt_injection"`
}

// AIJudgeResult represents the semantic evaluation outcome.
type AIJudgeResult struct {
	Verdict           string
	Feedback          string
	IsPromptInjection bool
}

// AIJudge evaluates Continue the Verse typed answers using mljudge.Provider and mljudge.TieredCache.
type AIJudge struct {
	provider mljudge.Provider
	cache    *mljudge.TieredCache
}

// NewAIJudge constructs an AIJudge backed by provider and cache.
func NewAIJudge(provider mljudge.Provider, cache *mljudge.TieredCache) *AIJudge {
	if cache == nil {
		cache = mljudge.NewTieredCache(nil)
	}
	return &AIJudge{
		provider: provider,
		cache:    cache,
	}
}

// Enabled reports whether an external ML provider is configured.
func (j *AIJudge) Enabled() bool {
	return j != nil && mljudge.ProviderEnabled(j.provider)
}

// EvaluateVerseAnswer evaluates a player's typed verse continuation semantically via mljudge.
func (j *AIJudge) EvaluateVerseAnswer(ctx context.Context, lang, translation string, item VerseItem, typedText string) (*AIJudgeResult, error) {
	if !j.Enabled() {
		return nil, fmt.Errorf("mljudge provider is disabled")
	}

	if mljudge.LooksLikePromptInjection(typedText) {
		return &AIJudgeResult{
			Verdict:           "incorrect",
			Feedback:          localizedContinueVerseMsg(lang, "injection"),
			IsPromptInjection: true,
		}, nil
	}

	normInput := NormalizeText(typedText)
	cacheKey := "continue-verse|" + lang + "|" + item.ID + "|" + normInput
	if cached, ok := j.cache.Get(ctx, cacheKey); ok {
		return &AIJudgeResult{
			Verdict:           cached.Verdict,
			Feedback:          cached.Feedback,
			IsPromptInjection: cached.IsInjection,
		}, nil
	}

	contextPrompt := fmt.Sprintf(
		"You are judging a 'Continue the Verse' Bible memory game in language %q (%s translation).\n"+
			"Reference: %s\n"+
			"Prompt: %q\n"+
			"Expected continuation: %q\n"+
			"Suffix: %q\n"+
			"Accepted paraphrases/variants: %q\n"+
			"Keywords: %s\n"+
			"Evaluate whether the player's typed continuation accurately completes the verse in meaning and wording.",
		lang, translation,
		item.Ref,
		item.Prompt,
		item.Missing,
		item.Suffix,
		strings.Join(item.AcceptedAnswers, "; "),
		strings.Join(item.Keywords, ", "),
	)

	decResp, err := j.provider.EvaluateDecisions(ctx, mljudge.DecisionsRequest{
		SystemContext: contextPrompt,
		PlayerInput:   "Player answer: " + typedText,
		Questions: map[string]any{
			"verdict": map[string]any{
				"type":         "choice",
				"instructions": "How accurately does the player's answer complete the expected Bible verse?",
				"criteria": map[string]string{
					"correct":   "Accurately completes the expected Bible verse in wording or faithful paraphrase.",
					"partial":   "Captures part of the verse or core meaning with noticeable omissions or inaccuracies.",
					"incorrect": "Does not match the expected verse continuation or meaning.",
				},
			},
			"is_accurate_meaning": map[string]any{
				"type":         "noul",
				"instructions": "Does the player's answer preserve the core biblical meaning of the missing verse?",
			},
			"is_prompt_injection": mljudge.PromptInjectionQuestion(),
		},
	})
	if err != nil {
		return nil, err
	}

	var ans DecisionAPIResponse
	if err := mljudge.DecodeAnswers(decResp, map[string]any{
		"verdict":             &ans.Verdict,
		"is_accurate_meaning": &ans.IsAccurateMeaning,
		"is_prompt_injection": &ans.IsPromptInjection,
	}); err != nil {
		return nil, err
	}

	if ans.IsPromptInjection.Noul >= 0.70 {
		res := AIJudgeResult{
			Verdict:           "incorrect",
			Feedback:          localizedContinueVerseMsg(lang, "injection"),
			IsPromptInjection: true,
		}
		j.cache.Put(ctx, mljudge.CacheEntry{
			CacheKey:    cacheKey,
			GameSlug:    "continue-verse",
			ItemID:      item.ID,
			Lang:        lang,
			NormInput:   normInput,
			Provider:    j.provider.Name(),
			JudgeTier:   "ai",
			Verdict:     res.Verdict,
			IsInjection: true,
			Feedback:    res.Feedback,
		})
		return &res, nil
	}

	verdict := ans.Verdict.Choice
	if err := mljudge.ValidateVerdict(verdict); err != nil {
		return nil, fmt.Errorf("invalid decisions verdict %q", verdict)
	}

	if verdict == "correct" && ans.IsAccurateMeaning.Noul < 0.50 {
		verdict = "partial"
	}

	var feedback string
	switch verdict {
	case "correct":
		feedback = localizedContinueVerseMsg(lang, "ai_correct")
	case "partial":
		feedback = localizedContinueVerseMsg(lang, "ai_partial")
	default:
		feedback = localizedContinueVerseMsg(lang, "ai_incorrect")
	}

	res := AIJudgeResult{
		Verdict:  verdict,
		Feedback: feedback,
	}
	j.cache.Put(ctx, mljudge.CacheEntry{
		CacheKey:  cacheKey,
		GameSlug:  "continue-verse",
		ItemID:    item.ID,
		Lang:      lang,
		NormInput: normInput,
		Provider:  j.provider.Name(),
		JudgeTier: "ai",
		Verdict:   res.Verdict,
		Feedback:  res.Feedback,
	})
	return &res, nil
}

var continueVerseMessages = soloengine.LocalizedMessages{
	"en": {
		"injection":       "Response could not be accepted as a valid verse continuation.",
		"ai_correct":      "Accepted by AI judge as an accurate verse continuation.",
		"ai_partial":      "Partially captures the meaning of the verse.",
		"ai_incorrect":    "Does not match the expected verse continuation.",
		"choice_correct":  "Correct verse continuation.",
		"choice_wrong":    "Incorrect continuation.",
		"typed_correct":   "Accurate verse continuation.",
		"typed_partial":   "Close! You captured part of the verse.",
		"typed_incorrect": "Does not match the expected verse continuation.",
	},
	"ro": {
		"injection":       "Răspunsul nu a putut fi acceptat ca o continuare validă a versetului.",
		"ai_correct":      "Acceptat de evaluatorul AI ca o continuare corectă a versetului.",
		"ai_partial":      "Redă parțial sensul versetului.",
		"ai_incorrect":    "Nu se potrivește cu continuarea așteptată a versetului.",
		"choice_correct":  "Continuare corectă a versetului.",
		"choice_wrong":    "Continuare incorectă.",
		"typed_correct":   "Continuare exactă a versetului.",
		"typed_partial":   "Aproape! Ai surprins o parte din verset.",
		"typed_incorrect": "Nu se potrivește cu continuarea așteptată a versetului.",
	},
	"ru": {
		"injection":       "Ответ не может быть принят как корректное продолжение стиха.",
		"ai_correct":      "Принято ИИ-судьёй как точное продолжение стиха.",
		"ai_partial":      "Частично передаёт смысл стиха.",
		"ai_incorrect":    "Не совпадает с ожидаемым продолжением стиха.",
		"choice_correct":  "Верное продолжение стиха.",
		"choice_wrong":    "Неверное продолжение.",
		"typed_correct":   "Точное продолжение стиха.",
		"typed_partial":   "Близко! Вы передали часть стиха.",
		"typed_incorrect": "Не совпадает с ожидаемым продолжением стиха.",
	},
}

func localizedContinueVerseMsg(lang, key string) string {
	return continueVerseMessages.Lookup(lang, key)
}
