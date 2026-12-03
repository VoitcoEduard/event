package continueverse

import (
	"embed"
	"fmt"
	"io/fs"
	"math/rand"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/biblepack"
)

//go:embed data/*.json
var embeddedPacks embed.FS

var expectedTranslations = biblepack.ExpectedTranslations

var validCategories = map[string]bool{
	"gospels":       true,
	"psalms":        true,
	"epistles":      true,
	"proverbs":      true,
	"old_testament": true,
}

var validDifficulties = map[string]bool{
	"easy":   true,
	"medium": true,
	"hard":   true,
}

var supportedModes = []string{
	"ladder",
	"easy",
	"medium",
	"hard",
}

// Bank holds validated verse packs indexed by language.
type Bank struct {
	packs map[string]*VersePack
}

// LoadDefaultBank loads and validates all embedded language packs.
func LoadDefaultBank() (*Bank, error) {
	return LoadBankFromFS(embeddedPacks)
}

// LoadBankFromFS loads and validates all verse packs from data/*.json in fsys.
func LoadBankFromFS(fsys fs.FS) (*Bank, error) {
	seenIDs := make(map[string]bool)
	packs, err := biblepack.LoadPacksFromFS(
		fsys,
		"data/*.json",
		func(p *VersePack) string { return p.Lang },
		func(p *VersePack) error { return ValidatePack(p, seenIDs) },
	)
	if err != nil {
		return nil, err
	}
	return &Bank{packs: packs}, nil
}

// ValidatePack enforces all schema, uniqueness, and minimum count invariants on a VersePack.
func ValidatePack(pack *VersePack, seenIDs map[string]bool) error {
	if pack == nil {
		return fmt.Errorf("pack is nil")
	}
	expectedTrans, ok := expectedTranslations[pack.Lang]
	if !ok {
		return fmt.Errorf("unsupported lang %q", pack.Lang)
	}
	if pack.Translation != expectedTrans {
		return fmt.Errorf("lang %q translation = %q, want %q", pack.Lang, pack.Translation, expectedTrans)
	}
	if len(pack.Items) < 60 {
		return fmt.Errorf("lang %q has %d items, want >= 60", pack.Lang, len(pack.Items))
	}
	if seenIDs == nil {
		seenIDs = make(map[string]bool)
	}

	counts := map[string]int{
		"easy":   0,
		"medium": 0,
		"hard":   0,
	}

	idPrefix := pack.Lang + "-"
	for i, item := range pack.Items {
		if !strings.HasPrefix(item.ID, idPrefix) || len(item.ID) <= len(idPrefix) {
			return fmt.Errorf("item[%d] id %q must be prefixed with %q", i, item.ID, idPrefix)
		}
		if seenIDs[item.ID] {
			return fmt.Errorf("duplicate item id %q", item.ID)
		}
		seenIDs[item.ID] = true

		if !validDifficulties[item.Difficulty] {
			return fmt.Errorf("item %s: invalid difficulty %q", item.ID, item.Difficulty)
		}
		if !validCategories[item.Category] {
			return fmt.Errorf("item %s: invalid category %q", item.ID, item.Category)
		}
		if strings.TrimSpace(item.Ref) == "" {
			return fmt.Errorf("item %s: empty ref", item.ID)
		}
		if strings.TrimSpace(item.Prompt) == "" {
			return fmt.Errorf("item %s: empty prompt", item.ID)
		}
		if strings.TrimSpace(item.Missing) == "" {
			return fmt.Errorf("item %s: empty missing", item.ID)
		}
		if strings.TrimSpace(item.Hint) == "" {
			return fmt.Errorf("item %s: empty hint", item.ID)
		}
		if strings.TrimSpace(item.Context) == "" {
			return fmt.Errorf("item %s: empty context", item.ID)
		}

		switch item.Difficulty {
		case "easy", "medium":
			if len(item.Distractors) != 3 {
				return fmt.Errorf("item %s: %s requires exactly 3 distractors, got %d", item.ID, item.Difficulty, len(item.Distractors))
			}
			missingTrimmed := strings.TrimSpace(item.Missing)
			seenDistractors := make(map[string]bool, 3)
			for dIdx, d := range item.Distractors {
				trimmed := strings.TrimSpace(d)
				if trimmed == "" {
					return fmt.Errorf("item %s: distractor[%d] is empty", item.ID, dIdx)
				}
				if trimmed == missingTrimmed {
					return fmt.Errorf("item %s: distractor[%d] duplicates missing text", item.ID, dIdx)
				}
				if seenDistractors[trimmed] {
					return fmt.Errorf("item %s: duplicate distractor %q", item.ID, trimmed)
				}
				seenDistractors[trimmed] = true
			}
		case "hard":
			nonEmptyKW := 0
			for kIdx, kw := range item.Keywords {
				if strings.TrimSpace(kw) == "" {
					return fmt.Errorf("item %s: keyword[%d] is empty", item.ID, kIdx)
				}
				nonEmptyKW++
			}
			if nonEmptyKW < 2 {
				return fmt.Errorf("item %s: hard requires >= 2 non-empty keywords, got %d", item.ID, nonEmptyKW)
			}
		}

		counts[item.Difficulty]++
	}

	for _, diff := range []string{"easy", "medium", "hard"} {
		if counts[diff] < 20 {
			return fmt.Errorf("lang %q difficulty %q has %d items, want >= 20", pack.Lang, diff, counts[diff])
		}
	}

	return nil
}

// Meta returns language metadata and item counts.
func (b *Bank) Meta(lang string, aiJudgeEnabled bool) (MetaResponse, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return MetaResponse{}, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	counts := map[string]int{
		"easy":   0,
		"medium": 0,
		"hard":   0,
	}
	for _, item := range pack.Items {
		counts[item.Difficulty]++
	}
	modes := make([]string, len(supportedModes))
	copy(modes, supportedModes)
	return MetaResponse{
		Lang:           pack.Lang,
		Translation:    pack.Translation,
		AIJudgeEnabled: aiJudgeEnabled,
		TotalItems:     len(pack.Items),
		Counts:         counts,
		Modes:          modes,
	}, nil
}

// PickDeck selects a shuffled deck of verse items for the given language and mode.
// For "ladder", it picks 3 easy + 4 medium + 3 hard = 10 items in ascending difficulty order.
// For single-difficulty modes, it picks up to min(roundCount, len(pool)) items (default 10).
func (b *Bank) PickDeck(lang, mode string, roundCount int, rng *rand.Rand) ([]VerseItem, string, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return nil, "", fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	if roundCount < 0 {
		return nil, "", fmt.Errorf("%w: roundCount must be >= 0", ErrInvalidInput)
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	byDiff := map[string][]VerseItem{
		"easy":   nil,
		"medium": nil,
		"hard":   nil,
	}
	for _, item := range pack.Items {
		byDiff[item.Difficulty] = append(byDiff[item.Difficulty], item)
	}

	shuffle := func(items []VerseItem) []VerseItem {
		out := make([]VerseItem, len(items))
		copy(out, items)
		rng.Shuffle(len(out), func(i, j int) {
			out[i], out[j] = out[j], out[i]
		})
		return out
	}

	switch mode {
	case "ladder":
		ladderSpec := []struct {
			diff  string
			count int
		}{
			{"easy", 3},
			{"medium", 4},
			{"hard", 3},
		}
		deck := make([]VerseItem, 0, 10)
		for _, step := range ladderSpec {
			pool := shuffle(byDiff[step.diff])
			if len(pool) < step.count {
				return nil, "", fmt.Errorf("not enough %s items for ladder in lang %q", step.diff, lang)
			}
			deck = append(deck, pool[:step.count]...)
		}
		return deck, pack.Translation, nil

	case "easy", "medium", "hard":
		pool := shuffle(byDiff[mode])
		if roundCount == 0 {
			roundCount = 10
		}
		if roundCount > len(pool) {
			roundCount = len(pool)
		}
		return pool[:roundCount], pack.Translation, nil

	default:
		return nil, "", fmt.Errorf("%w: unsupported mode %q", ErrInvalidInput, mode)
	}
}
