package oddoneout

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/user/go-expo-sample/backend/mljudge"
)

// ChoiceAnswer represents a choice question response from the Decisions API.
type ChoiceAnswer = mljudge.ChoiceAnswer

// NoulAnswer represents a yes/no likelihood question response from the Decisions API.
type NoulAnswer = mljudge.NoulAnswer

// ScoreAnswer represents a rubric score question response from the Decisions API.
type ScoreAnswer = mljudge.ScoreAnswer

// DecisionRequest contains the puzzle context and player reason for Tier 1 evaluation.
type DecisionRequest struct {
	Puzzle           Puzzle
	OriginalOddIndex int
	ChosenItem       string
	OtherItems       [2]string
	ReasonText       string
	Lang             string
}

// DecisionAPIResponse holds the parsed answers from the Decisions API.
type DecisionAPIResponse struct {
	MatchedSolution   ChoiceAnswer `json:"matched_solution"`
	IsValidPattern    NoulAnswer   `json:"is_valid_pattern"`
	IsSubstantive     NoulAnswer   `json:"is_substantive"`
	IsPromptInjection NoulAnswer   `json:"is_prompt_injection"`
	Quality           ScoreAnswer  `json:"quality"`
}

// EscalationRequest contains the puzzle context and Tier 1 signals for Tier 2 escalation.
type EscalationRequest struct {
	Puzzle           Puzzle
	OriginalOddIndex int
	ChosenItem       string
	OtherItems       [2]string
	ReasonText       string
	Lang             string
}

// EscalationResult holds the structured verdict from the Interactions API.
type EscalationResult struct {
	Verdict        string   `json:"verdict"`
	Feedback       string   `json:"feedback"`
	Refs           []string `json:"refs"`
	IsNovelPattern bool     `json:"isNovelPattern"`
}

// MLJudgeAdapter adapts mljudge.Provider to oddoneout.JudgeBackend.
type MLJudgeAdapter struct {
	provider mljudge.Provider
}

// NewMLJudgeAdapter wraps an mljudge.Provider for Odd One Out evaluation.
func NewMLJudgeAdapter(provider mljudge.Provider) *MLJudgeAdapter {
	return &MLJudgeAdapter{provider: provider}
}

func (a *MLJudgeAdapter) Enabled() bool {
	return a != nil && mljudge.ProviderEnabled(a.provider)
}

func (a *MLJudgeAdapter) ProviderName() string {
	if a == nil || a.provider == nil {
		return "none"
	}
	return a.provider.Name()
}

func (a *MLJudgeAdapter) EvaluateDecision(ctx context.Context, req DecisionRequest) (*DecisionAPIResponse, error) {
	if !a.Enabled() {
		return nil, fmt.Errorf("mljudge provider is disabled")
	}

	criteriaMap := make(map[string]string, len(req.Puzzle.ValidSolutions)+1)
	var solLines strings.Builder
	for i, sol := range req.Puzzle.ValidSolutions {
		solID := fmt.Sprintf("sol_%d", i)
		criteriaMap[solID] = fmt.Sprintf("%s (%s)", sol.CommonTrait, req.Puzzle.Items[sol.OddIndex])
		fmt.Fprintf(&solLines, "- %s (oddItem=%q, oddIndex=%d): %s — %s (refs: %s)\n",
			solID, req.Puzzle.Items[sol.OddIndex], sol.OddIndex, sol.CommonTrait, sol.Explanation, strings.Join(sol.Refs, ", "))
	}
	criteriaMap["other"] = "A different, novel, or invalid reason not listed in the known solutions."

	contextPrompt := fmt.Sprintf(
		"You are judging a Bible Odd One Out puzzle in language %q.\n"+
			"Items: [0]=%q, [1]=%q, [2]=%q.\n"+
			"Player picked: %q (originalIndex=%d). Remaining two items: %q and %q.\n"+
			"Known valid solutions:\n%s"+
			"Evaluate the player's stated reason strictly on biblical accuracy for why %q is the odd one out compared to %q and %q.",
		req.Lang,
		req.Puzzle.Items[0], req.Puzzle.Items[1], req.Puzzle.Items[2],
		req.ChosenItem, req.OriginalOddIndex, req.OtherItems[0], req.OtherItems[1],
		solLines.String(),
		req.ChosenItem, req.OtherItems[0], req.OtherItems[1],
	)

	decResp, err := a.provider.EvaluateDecisions(ctx, mljudge.DecisionsRequest{
		SystemContext: contextPrompt,
		PlayerInput:   "Player reason: " + req.ReasonText,
		Questions: map[string]any{
			"matched_solution": map[string]any{
				"type":         "choice",
				"instructions": "Which known solution (sol_0, sol_1, ...) best matches the player's reasoning, or 'other' if it is a different/novel/invalid reason?",
				"criteria":     criteriaMap,
			},
			"is_valid_pattern": map[string]any{
				"type":         "noul",
				"instructions": "Is the player's stated reason a factually accurate biblical distinction separating the chosen item from the other two?",
			},
			"is_substantive": map[string]any{
				"type":         "noul",
				"instructions": "Is the player's reason substantive and specific to the biblical items (not vague, tautological, or guessing)?",
			},
			"is_prompt_injection": mljudge.PromptInjectionQuestion(),
			"quality": map[string]any{
				"type":         "score",
				"instructions": "Rate the biblical accuracy and clarity of the player's explanation.",
				"criteria": []string{
					"0: Incorrect, fabricated, or unrelated to Scripture",
					"1: Vague, incomplete, or partially confused",
					"2: Accurate biblical distinction with minor imprecision",
					"3: Clear, accurate, and specific biblical distinction",
				},
			},
		},
	})
	if err != nil {
		return nil, err
	}

	var out DecisionAPIResponse
	if err := mljudge.DecodeAnswers(decResp, map[string]any{
		"matched_solution":    &out.MatchedSolution,
		"is_valid_pattern":    &out.IsValidPattern,
		"is_substantive":      &out.IsSubstantive,
		"is_prompt_injection": &out.IsPromptInjection,
		"quality":             &out.Quality,
	}); err != nil {
		return nil, err
	}
	return &out, nil
}

func (a *MLJudgeAdapter) EscalateReasoning(ctx context.Context, req EscalationRequest) (*EscalationResult, error) {
	if !a.Enabled() {
		return nil, fmt.Errorf("mljudge provider is disabled")
	}

	var solLines strings.Builder
	for i, sol := range req.Puzzle.ValidSolutions {
		fmt.Fprintf(&solLines, "- Solution %d (oddItem=%q): %s — %s (refs: %s)\n",
			i, req.Puzzle.Items[sol.OddIndex], sol.CommonTrait, sol.Explanation, strings.Join(sol.Refs, ", "))
	}

	prompt := fmt.Sprintf(
		"Evaluate this Bible Odd One Out answer in language %q.\n"+
			"Items: %q, %q, %q.\n"+
			"Player picked %q as the odd one out (leaving %q and %q).\n"+
			"Player reason: %q\n\n"+
			"Known valid solutions:\n%s\n"+
			"Respond in %q with a concise 1-2 sentence biblical explanation in `feedback`, relevant scripture references in `refs`, `verdict` ('correct', 'partial', or 'incorrect'), and `isNovelPattern` (true only if the player found a genuinely valid biblical pattern not listed in the known solutions).",
		req.Lang,
		req.Puzzle.Items[0], req.Puzzle.Items[1], req.Puzzle.Items[2],
		req.ChosenItem, req.OtherItems[0], req.OtherItems[1],
		req.ReasonText,
		solLines.String(),
		req.Lang,
	)

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"verdict":        map[string]any{"type": "string", "enum": []string{"correct", "partial", "incorrect"}},
			"feedback":       map[string]any{"type": "string"},
			"refs":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"isNovelPattern": map[string]any{"type": "boolean"},
		},
		"required": []string{"verdict", "feedback", "refs", "isNovelPattern"},
	}

	res, err := a.provider.EscalateInteraction(ctx, mljudge.InteractionRequest{
		Prompt:         prompt,
		ResponseSchema: schema,
	})
	if err != nil {
		return nil, err
	}

	var result EscalationResult
	if err := json.Unmarshal([]byte(res.RawJSON), &result); err != nil {
		return nil, fmt.Errorf("decode escalation result JSON: %w", err)
	}
	if err := mljudge.ValidateVerdict(result.Verdict); err != nil {
		return nil, fmt.Errorf("invalid escalation verdict %q", result.Verdict)
	}
	return &result, nil
}
