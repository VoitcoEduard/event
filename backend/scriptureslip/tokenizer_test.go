package scriptureslip

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestTokenizerMatchesPythonGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/tokenizer_golden.json")
	if err != nil {
		t.Fatalf("read golden fixture: %v", err)
	}
	var fixture struct {
		Cases []struct {
			Lang  string       `json:"lang"`
			Text  string       `json:"text"`
			Words []WordToken  `json:"words"`
			Parts []RenderPart `json:"parts"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatalf("decode golden fixture: %v", err)
	}
	if len(fixture.Cases) < 10 {
		t.Fatalf("expected >= 10 golden cases, got %d", len(fixture.Cases))
	}

	for i, tc := range fixture.Cases {
		gotWords := SplitWords(tc.Text)
		if !reflect.DeepEqual(gotWords, tc.Words) {
			t.Fatalf("case[%d] (%s) SplitWords mismatch:\ngot:  %+v\nwant: %+v", i, tc.Lang, gotWords, tc.Words)
		}
		gotParts := RenderParts(tc.Text)
		if !reflect.DeepEqual(gotParts, tc.Parts) {
			t.Fatalf("case[%d] (%s) RenderParts mismatch:\ngot:  %+v\nwant: %+v", i, tc.Lang, gotParts, tc.Parts)
		}
	}
}

func TestRenderPartsSerializesZeroIndexAndStart(t *testing.T) {
	parts := RenderParts("Веру возбуждает раздоры.")
	raw, err := json.Marshal(parts)
	if err != nil {
		t.Fatalf("marshal parts: %v", err)
	}
	var decoded []map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal parts: %v", err)
	}
	if len(decoded) == 0 {
		t.Fatal("expected non-empty parts")
	}
	first := decoded[0]
	if first["type"] != "word" {
		t.Fatalf("expected first part type=word, got %v", first["type"])
	}
	if idx, ok := first["index"].(float64); !ok || idx != 0 {
		t.Fatalf("expected first word JSON to include index:0, got %v (present=%v)", first["index"], ok)
	}
	if start, ok := first["start"].(float64); !ok || start != 0 {
		t.Fatalf("expected first word JSON to include start:0, got %v (present=%v)", first["start"], ok)
	}
}
