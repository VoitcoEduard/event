package oddoneout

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
	"people":  true,
	"books":   true,
	"places":  true,
	"events":  true,
	"objects": true,
}

var validDifficulties = map[string]bool{
	"easy":        true,
	"medium":      true,
	"hard":        true,
	"very_subtle": true,
	"expert":      true,
}

var supportedModes = []string{
	"ladder",
	"easy",
	"medium",
	"hard",
	"very_subtle",
	"expert",
}

// Bank holds validated puzzle packs indexed by language.
type Bank struct {
	packs map[string]*PuzzlePack
}

// LoadDefaultBank loads and validates all embedded language packs.
func LoadDefaultBank() (*Bank, error) {
	return LoadBankFromFS(embeddedPacks)
}

// LoadBankFromFS loads and validates all puzzle packs from data/*.json in fsys.
func LoadBankFromFS(fsys fs.FS) (*Bank, error) {
	seenIDs := make(map[string]bool)
	packs, err := biblepack.LoadPacksFromFS(
		fsys,
		"data/*.json",
		func(p *PuzzlePack) string { return p.Lang },
		func(p *PuzzlePack) error { return ValidatePack(p, seenIDs) },
	)
	if err != nil {
		return nil, err
	}
	return &Bank{packs: packs}, nil
}

// ValidatePack enforces all schema, uniqueness, and minimum count invariants on a PuzzlePack.
func ValidatePack(pack *PuzzlePack, seenIDs map[string]bool) error {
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
	if seenIDs == nil {
		seenIDs = make(map[string]bool)
	}

	counts := map[string]int{
		"easy":        0,
		"medium":      0,
		"hard":        0,
		"very_subtle": 0,
		"expert":      0,
	}

	idPrefix := pack.Lang + "-"
	for i, p := range pack.Puzzles {
		if !strings.HasPrefix(p.ID, idPrefix) || len(p.ID) <= len(idPrefix) {
			return fmt.Errorf("puzzle[%d] id %q must be prefixed with %q", i, p.ID, idPrefix)
		}
		if seenIDs[p.ID] {
			return fmt.Errorf("duplicate puzzle id %q", p.ID)
		}
		seenIDs[p.ID] = true

		if !validDifficulties[p.Difficulty] {
			return fmt.Errorf("puzzle %s: invalid difficulty %q", p.ID, p.Difficulty)
		}
		if !validCategories[p.Category] {
			return fmt.Errorf("puzzle %s: invalid category %q", p.ID, p.Category)
		}

		// Items: 3 non-empty and pairwise distinct.
		itemSet := make(map[string]bool, 3)
		for idx, item := range p.Items {
			trimmed := strings.TrimSpace(item)
			if trimmed == "" {
				return fmt.Errorf("puzzle %s: item[%d] is empty", p.ID, idx)
			}
			key := strings.ToLower(trimmed)
			if itemSet[key] {
				return fmt.Errorf("puzzle %s: duplicate item %q", p.ID, item)
			}
			itemSet[key] = true
		}

		switch p.Mode {
		case "classic":
			if p.Difficulty == "expert" {
				return fmt.Errorf("puzzle %s: classic mode cannot have expert difficulty", p.ID)
			}
			if p.OddIndex < 0 || p.OddIndex > 2 {
				return fmt.Errorf("puzzle %s: invalid oddIndex %d", p.ID, p.OddIndex)
			}
			if strings.TrimSpace(p.Hint) == "" {
				return fmt.Errorf("puzzle %s: classic mode requires non-empty hint", p.ID)
			}
			if strings.TrimSpace(p.CommonTrait) == "" {
				return fmt.Errorf("puzzle %s: classic mode requires non-empty commonTrait", p.ID)
			}
			if strings.TrimSpace(p.Explanation) == "" {
				return fmt.Errorf("puzzle %s: classic mode requires non-empty explanation", p.ID)
			}
			if err := validateRefs(p.ID, p.Refs); err != nil {
				return err
			}
		case "open_reason":
			if p.Difficulty != "expert" {
				return fmt.Errorf("puzzle %s: open_reason mode requires difficulty expert, got %q", p.ID, p.Difficulty)
			}
			if len(p.ValidSolutions) < 2 {
				return fmt.Errorf("puzzle %s: open_reason requires >= 2 validSolutions, got %d", p.ID, len(p.ValidSolutions))
			}
			distinctOdds := make(map[int]bool, 3)
			for sIdx, sol := range p.ValidSolutions {
				if sol.OddIndex < 0 || sol.OddIndex > 2 {
					return fmt.Errorf("puzzle %s solution[%d]: invalid oddIndex %d", p.ID, sIdx, sol.OddIndex)
				}
				distinctOdds[sol.OddIndex] = true
				if strings.TrimSpace(sol.CommonTrait) == "" {
					return fmt.Errorf("puzzle %s solution[%d]: empty commonTrait", p.ID, sIdx)
				}
				if strings.TrimSpace(sol.Explanation) == "" {
					return fmt.Errorf("puzzle %s solution[%d]: empty explanation", p.ID, sIdx)
				}
				if err := validateRefs(fmt.Sprintf("%s solution[%d]", p.ID, sIdx), sol.Refs); err != nil {
					return err
				}
				if len(sol.Keywords) < 2 {
					return fmt.Errorf("puzzle %s solution[%d]: requires >= 2 keywords, got %d", p.ID, sIdx, len(sol.Keywords))
				}
				for kIdx, kw := range sol.Keywords {
					if strings.TrimSpace(kw) == "" {
						return fmt.Errorf("puzzle %s solution[%d]: keyword[%d] is empty", p.ID, sIdx, kIdx)
					}
				}
			}
			if len(distinctOdds) < 2 {
				return fmt.Errorf("puzzle %s: open_reason validSolutions must cover >= 2 distinct oddIndex values", p.ID)
			}
			if len(p.FallbackDistractors) < 2 {
				return fmt.Errorf("puzzle %s: open_reason requires >= 2 fallbackDistractors, got %d", p.ID, len(p.FallbackDistractors))
			}
			for dIdx, d := range p.FallbackDistractors {
				if strings.TrimSpace(d) == "" {
					return fmt.Errorf("puzzle %s: fallbackDistractors[%d] is empty", p.ID, dIdx)
				}
			}
		default:
			return fmt.Errorf("puzzle %s: invalid mode %q", p.ID, p.Mode)
		}

		counts[p.Difficulty]++
	}

	minCounts := map[string]int{
		"easy":        10,
		"medium":      10,
		"hard":        10,
		"very_subtle": 10,
		"expert":      8,
	}
	for diff, minCount := range minCounts {
		if counts[diff] < minCount {
			return fmt.Errorf("lang %q difficulty %q has %d puzzles, want >= %d", pack.Lang, diff, counts[diff], minCount)
		}
	}

	return nil
}

func validateRefs(label string, refs []string) error {
	if len(refs) < 1 {
		return fmt.Errorf("puzzle %s: requires >= 1 ref", label)
	}
	for idx, ref := range refs {
		if strings.TrimSpace(ref) == "" {
			return fmt.Errorf("puzzle %s: ref[%d] is empty", label, idx)
		}
	}
	return nil
}

// Meta returns language metadata and puzzle counts.
func (b *Bank) Meta(lang string, aiJudgeEnabled bool) (MetaResponse, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return MetaResponse{}, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	counts := map[string]int{
		"easy":        0,
		"medium":      0,
		"hard":        0,
		"very_subtle": 0,
		"expert":      0,
		"total":       len(pack.Puzzles),
	}
	for _, p := range pack.Puzzles {
		counts[p.Difficulty]++
	}
	modes := make([]string, len(supportedModes))
	copy(modes, supportedModes)
	return MetaResponse{
		Lang:           pack.Lang,
		Translation:    pack.Translation,
		AIJudgeEnabled: aiJudgeEnabled,
		Counts:         counts,
		Modes:          modes,
	}, nil
}

// Translation returns the translation name for the given language, or empty if unknown.
func (b *Bank) Translation(lang string) string {
	if pack, ok := b.packs[lang]; ok {
		return pack.Translation
	}
	return ""
}

// PickDeck selects and shuffles a deck of puzzles for the given language and mode.
func (b *Bank) PickDeck(lang, mode string, rng *rand.Rand) ([]Puzzle, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return nil, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	byDiff := func(diff string) []Puzzle {
		var out []Puzzle
		for _, p := range pack.Puzzles {
			if p.Difficulty == diff {
				out = append(out, p)
			}
		}
		rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
		return out
	}

	switch mode {
	case "ladder":
		tiers := []struct {
			diff  string
			count int
		}{
			{"easy", 3},
			{"medium", 3},
			{"hard", 2},
			{"very_subtle", 2},
		}
		deck := make([]Puzzle, 0, 10)
		for _, t := range tiers {
			pool := byDiff(t.diff)
			n := min(t.count, len(pool))
			deck = append(deck, pool[:n]...)
		}
		return deck, nil

	case "easy", "medium", "hard", "very_subtle":
		pool := byDiff(mode)
		n := min(10, len(pool))
		return pool[:n], nil

	case "expert":
		var pool []Puzzle
		for _, p := range pack.Puzzles {
			if p.Mode == "open_reason" {
				pool = append(pool, p)
			}
		}
		rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		n := min(6, len(pool))
		return pool[:n], nil

	default:
		return nil, fmt.Errorf("%w: unsupported mode %q", ErrInvalidInput, mode)
	}
}
