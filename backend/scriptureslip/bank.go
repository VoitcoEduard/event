package scriptureslip

import (
	"embed"
	"fmt"
	"io/fs"
	"math/rand"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/biblepack"
)

//go:embed data/*.json.gz
var embeddedPacks embed.FS

var validModes = []string{"endless", "classic"}
var validDifficulties = []string{"all", "easy", "medium", "hard"}

// Bank holds validated Scripture Slip puzzle packs indexed by language.
type Bank struct {
	packs map[string]*PuzzlePack
}

// LoadDefaultBank loads and validates all embedded gzipped puzzle packs.
func LoadDefaultBank() (*Bank, error) {
	return LoadBankFromFS(embeddedPacks)
}

// LoadBankFromFS loads and validates all puzzle packs from data/*.json* in fsys.
func LoadBankFromFS(fsys fs.FS) (*Bank, error) {
	seenIDs := make(map[string]bool)
	packs, err := biblepack.LoadPacksFromFS(
		fsys,
		"data/*.json*",
		func(p *PuzzlePack) string { return p.Lang },
		func(p *PuzzlePack) error { return ValidatePack(p, seenIDs) },
	)
	if err != nil {
		return nil, err
	}
	return &Bank{packs: packs}, nil
}

// ValidatePack verifies schema, uniqueness, and rune-offset alignment for every puzzle.
func ValidatePack(pack *PuzzlePack, seenIDs map[string]bool) error {
	if pack == nil {
		return fmt.Errorf("pack is nil")
	}
	expectedTrans, ok := biblepack.CanonicalTranslation(pack.Lang)
	if !ok {
		return fmt.Errorf("unsupported lang %q", pack.Lang)
	}
	if pack.Translation != expectedTrans {
		return fmt.Errorf("lang %q translation = %q, want %q", pack.Lang, pack.Translation, expectedTrans)
	}
	if len(pack.Puzzles) == 0 {
		return fmt.Errorf("lang %q has no puzzles", pack.Lang)
	}
	if seenIDs == nil {
		seenIDs = make(map[string]bool)
	}

	for i, p := range pack.Puzzles {
		if strings.TrimSpace(p.ID) == "" {
			return fmt.Errorf("puzzle[%d]: empty id", i)
		}
		if seenIDs[p.ID] {
			return fmt.Errorf("duplicate puzzle id %q", p.ID)
		}
		seenIDs[p.ID] = true

		if strings.TrimSpace(p.DisplayText) == "" || strings.TrimSpace(p.OriginalText) == "" {
			return fmt.Errorf("puzzle %s: empty text", p.ID)
		}
		if p.IsModified {
			if p.DisplayText == p.OriginalText || p.FlawedWord == p.OriginalWord {
				return fmt.Errorf("puzzle %s: modified puzzle has identical display/original text", p.ID)
			}
			runes := []rune(p.DisplayText)
			if p.FlawedStart < 0 || p.FlawedEnd <= p.FlawedStart || p.FlawedEnd > len(runes) {
				return fmt.Errorf("puzzle %s: invalid rune span [%d:%d] for len %d", p.ID, p.FlawedStart, p.FlawedEnd, len(runes))
			}
			if string(runes[p.FlawedStart:p.FlawedEnd]) != p.FlawedWord {
				return fmt.Errorf("puzzle %s: span %q != flawedWord %q", p.ID, string(runes[p.FlawedStart:p.FlawedEnd]), p.FlawedWord)
			}
		}
	}
	return nil
}

// Meta returns puzzle counts and supported modes/difficulties for lang.
func (b *Bank) Meta(lang string) (MetaResponse, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return MetaResponse{}, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	counts := map[string]int{
		"total":  len(pack.Puzzles),
		"flawed": 0,
		"clean":  0,
		"easy":   0,
		"medium": 0,
		"hard":   0,
	}
	for _, p := range pack.Puzzles {
		if p.IsModified {
			counts["flawed"]++
			if p.Difficulty != "" {
				counts[p.Difficulty]++
			}
		} else {
			counts["clean"]++
		}
	}

	modes := append([]string(nil), validModes...)
	diffs := append([]string(nil), validDifficulties...)
	return MetaResponse{
		Lang:         pack.Lang,
		Translation:  pack.Translation,
		TotalPuzzles: len(pack.Puzzles),
		Counts:       counts,
		Modes:        modes,
		Difficulties: diffs,
	}, nil
}

// Translation returns the canonical translation label for lang.
func (b *Bank) Translation(lang string) string {
	if pack, ok := b.packs[lang]; ok {
		return pack.Translation
	}
	return ""
}

// PickRandom selects a single puzzle for endless mode, mixing ~50% clean controls with
// modified puzzles (filtered by difficulty when difficulty != "all"), avoiding excludeIDs.
func (b *Bank) PickRandom(lang, difficulty string, excludeIDs map[string]bool, wantModified bool, rng *rand.Rand) (Puzzle, bool, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return Puzzle{}, false, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	candidates := filterPool(pack.Puzzles, difficulty, wantModified, excludeIDs)
	if len(candidates) == 0 {
		// Relax excludeIDs if exhausted
		candidates = filterPool(pack.Puzzles, difficulty, wantModified, nil)
	}
	if len(candidates) == 0 {
		// Relax wantModified if one side is empty for a difficulty
		candidates = filterPool(pack.Puzzles, difficulty, !wantModified, excludeIDs)
	}
	if len(candidates) == 0 {
		candidates = pack.Puzzles
	}
	if len(candidates) == 0 {
		return Puzzle{}, false, nil
	}
	return candidates[rng.Intn(len(candidates))], true, nil
}

// PickClassicDeck builds a balanced 50/50 deck of count puzzles for classic mode.
func (b *Bank) PickClassicDeck(lang, difficulty string, count int, rng *rand.Rand) ([]Puzzle, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return nil, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	if count <= 0 {
		count = 10
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	flawed := filterPool(pack.Puzzles, difficulty, true, nil)
	clean := filterPool(pack.Puzzles, difficulty, false, nil)
	rng.Shuffle(len(flawed), func(i, j int) { flawed[i], flawed[j] = flawed[j], flawed[i] })
	rng.Shuffle(len(clean), func(i, j int) { clean[i], clean[j] = clean[j], clean[i] })

	wantFlawed := count / 2
	wantClean := count - wantFlawed
	if len(flawed) < wantFlawed {
		wantFlawed = len(flawed)
		wantClean = min(count-wantFlawed, len(clean))
	} else if len(clean) < wantClean {
		wantClean = len(clean)
		wantFlawed = min(count-wantClean, len(flawed))
	}

	deck := make([]Puzzle, 0, wantFlawed+wantClean)
	deck = append(deck, flawed[:wantFlawed]...)
	deck = append(deck, clean[:wantClean]...)
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck, nil
}

func filterPool(all []Puzzle, difficulty string, wantModified bool, exclude map[string]bool) []Puzzle {
	out := make([]Puzzle, 0, len(all)/4)
	for _, p := range all {
		if len(exclude) > 0 && exclude[p.ID] {
			continue
		}
		if p.IsModified != wantModified {
			continue
		}
		// Clean controls have empty difficulty and participate in every difficulty filter
		if wantModified && difficulty != "" && difficulty != "all" && p.Difficulty != difficulty {
			continue
		}
		out = append(out, p)
	}
	return out
}
