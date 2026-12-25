package oddoneout

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/user/go-expo-sample/backend/mljudge"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func testOpenPuzzle() Puzzle {
	return Puzzle{
		ID:         "en-exp-1",
		Difficulty: "expert",
		Mode:       "open_reason",
		Category:   "people",
		Items:      [3]string{"Moses", "Elijah", "David"},
		ValidSolutions: []ValidSolution{
			{
				OddIndex:    2,
				CommonTrait: "Appeared at the Transfiguration",
				Explanation: "Moses and Elijah appeared with Jesus on the mount of Transfiguration.",
				Refs:        []string{"Matthew 17:3"},
				Keywords:    []string{"transfiguration", "mount", "jesus"},
			},
			{
				OddIndex:    1,
				CommonTrait: "Authors/psalmists or kings/lawgiver",
				Explanation: "Elijah left no canonical book, whereas Moses wrote the Torah and David wrote Psalms.",
				Refs:        []string{"Deuteronomy 31:9", "Psalm 3:1"},
				Keywords:    []string{"wrote", "book", "psalms"},
			},
		},
		FallbackDistractors: []string{
			"Only one lived in Egypt",
			"Only one was a prophet",
		},
	}
}

func TestGeminiClientEvaluateDecision(t *testing.T) {
	var capturedPath string
	var capturedKey string
	var capturedBody map[string]any

	provider := mljudge.NewGeminiProvider(mljudge.GeminiConfig{
		APIKey:        "test-api-key",
		DecisionModel: "gemini-decision-1",
		BaseURL:       "https://mock.gemini.local",
	})
	provider.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			capturedPath = r.URL.Path
			capturedKey = r.Header.Get("x-goog-api-key")
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &capturedBody)
			respJSON := `{
				"answers": {
					"matched_solution": {"choice": "sol_0", "confidence": 0.91},
					"is_valid_pattern": {"noul": 0.88},
					"is_substantive": {"noul": 0.95},
					"is_prompt_injection": {"noul": 0.02},
					"quality": {"score": 2.7}
				}
			}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(respJSON)),
			}, nil
		}),
	}
	client := NewMLJudgeAdapter(provider)

	resp, err := client.EvaluateDecision(context.Background(), DecisionRequest{
		Puzzle:           testOpenPuzzle(),
		OriginalOddIndex: 2,
		ChosenItem:       "David",
		OtherItems:       [2]string{"Moses", "Elijah"},
		ReasonText:       "Moses and Elijah appeared at the Transfiguration",
		Lang:             "en",
	})
	if err != nil {
		t.Fatalf("EvaluateDecision error: %v", err)
	}
	if capturedPath != "/v1beta/decisions" {
		t.Fatalf("path = %q, want /v1beta/decisions", capturedPath)
	}
	if capturedKey != "test-api-key" {
		t.Fatalf("x-goog-api-key = %q, want test-api-key", capturedKey)
	}
	if capturedBody["model"] != "gemini-decision-1" {
		t.Fatalf("model = %v, want gemini-decision-1", capturedBody["model"])
	}
	if resp.MatchedSolution.Choice != "sol_0" || resp.MatchedSolution.Confidence != 0.91 {
		t.Fatalf("unexpected matched_solution: %+v", resp.MatchedSolution)
	}
	if resp.IsValidPattern.Noul != 0.88 || resp.Quality.Score != 2.7 {
		t.Fatalf("unexpected scores: %+v", resp)
	}
}

func TestGeminiClientEscalateReasoningStripsFences(t *testing.T) {
	var capturedPath string

	provider := mljudge.NewGeminiProvider(mljudge.GeminiConfig{
		APIKey:          "test-api-key",
		EscalationModel: "gemini-4-hydrogen",
		BaseURL:         "https://mock.gemini.local",
	})
	provider.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			capturedPath = r.URL.Path
			respJSON := `{
				"steps": [
					{"type": "thought", "content": [{"type": "text", "text": "thinking..."}]},
					{"type": "model_output", "content": [
						{"type": "text", "text": "` + "```json\\n" + `{\"verdict\":\"correct\",\"feedback\":\"Valid novel contrast.\",\"refs\":[\"1 Kings 19:8\"],\"isNovelPattern\":true}` + "\\n```" + `"}
					]}
				]
			}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(respJSON)),
			}, nil
		}),
	}
	client := NewMLJudgeAdapter(provider)

	res, err := client.EscalateReasoning(context.Background(), EscalationRequest{
		Puzzle:           testOpenPuzzle(),
		OriginalOddIndex: 2,
		ChosenItem:       "David",
		OtherItems:       [2]string{"Moses", "Elijah"},
		ReasonText:       "Moses and Elijah fasted 40 days without food or water",
		Lang:             "en",
	})
	if err != nil {
		t.Fatalf("EscalateReasoning error: %v", err)
	}
	if capturedPath != "/v1/interactions" {
		t.Fatalf("path = %q, want /v1/interactions", capturedPath)
	}
	if res.Verdict != "correct" || !res.IsNovelPattern || len(res.Refs) != 1 || res.Refs[0] != "1 Kings 19:8" {
		t.Fatalf("unexpected escalation result: %+v", res)
	}
}
