package truename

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
	"person": true,
	"place":  true,
	"other":  true,
}

var validDifficulties = map[string]bool{
	"easy":   true,
	"medium": true,
	"hard":   true,
}

const (
	// TopicPeople restricts items to biblical/fake people's names.
	TopicPeople = "people"
	// TopicOther restricts items to biblical/fake places and other terms.
	TopicOther = "other"
)

var supportedTopics = []string{
	TopicPeople,
	TopicOther,
}

var supportedModes = []string{
	"ladder",
	"random",
	"easy",
	"medium",
	"hard",
}

const defaultRoundCount = 12

func normalizeTopic(topic string) (string, error) {
	trimmed := strings.TrimSpace(topic)
	if trimmed == "" {
		return TopicPeople, nil
	}
	switch trimmed {
	case TopicPeople, TopicOther:
		return trimmed, nil
	default:
		return "", fmt.Errorf("%w: unsupported topic %q", ErrInvalidInput, topic)
	}
}

func matchesTopic(item Item, topic string) bool {
	if topic == TopicOther {
		return item.Category != "person"
	}
	return item.Category == "person"
}

// Bank holds validated item packs indexed by language.
type Bank struct {
	packs map[string]*ItemPack
}

// LoadDefaultBank loads and validates all embedded language packs.
func LoadDefaultBank() (*Bank, error) {
	return LoadBankFromFS(embeddedPacks)
}

// LoadBankFromFS loads and validates all item packs from data/*.json in fsys.
func LoadBankFromFS(fsys fs.FS) (*Bank, error) {
	seenIDs := make(map[string]bool)
	packs, err := biblepack.LoadPacksFromFS(
		fsys,
		"data/*.json",
		func(p *ItemPack) string { return p.Lang },
		func(p *ItemPack) error { return ValidatePack(p, seenIDs) },
	)
	if err != nil {
		return nil, err
	}
	return &Bank{packs: packs}, nil
}

// ValidatePack enforces schema, uniqueness, balance, and minimum count invariants on an ItemPack.
func ValidatePack(pack *ItemPack, seenIDs map[string]bool) error {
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
	if len(pack.Items) < 60 {
		return fmt.Errorf("lang %q has %d items, want >= 60", pack.Lang, len(pack.Items))
	}

	seenNames := make(map[string]bool, len(pack.Items))
	trueCounts := map[string]int{"easy": 0, "medium": 0, "hard": 0}
	falseCounts := map[string]int{"easy": 0, "medium": 0, "hard": 0}
	personTrueCounts := map[string]int{"easy": 0, "medium": 0, "hard": 0}
	personFalseCounts := map[string]int{"easy": 0, "medium": 0, "hard": 0}

	idPrefix := pack.Lang + "-"
	for i, item := range pack.Items {
		if !strings.HasPrefix(item.ID, idPrefix) || len(item.ID) <= len(idPrefix) {
			return fmt.Errorf("item[%d] id %q must be prefixed with %q", i, item.ID, idPrefix)
		}
		if seenIDs[item.ID] {
			return fmt.Errorf("duplicate item id %q", item.ID)
		}
		seenIDs[item.ID] = true

		trimmedName := strings.TrimSpace(item.Name)
		if trimmedName == "" {
			return fmt.Errorf("item %s: name is empty", item.ID)
		}
		nameKey := strings.ToLower(trimmedName)
		if seenNames[nameKey] {
			return fmt.Errorf("item %s: duplicate name %q", item.ID, item.Name)
		}
		seenNames[nameKey] = true

		if !validDifficulties[item.Difficulty] {
			return fmt.Errorf("item %s: invalid difficulty %q", item.ID, item.Difficulty)
		}
		if !validCategories[item.Category] {
			return fmt.Errorf("item %s: invalid category %q", item.ID, item.Category)
		}
		if strings.TrimSpace(item.Summary) == "" {
			return fmt.Errorf("item %s: summary is empty", item.ID)
		}

		if item.IsTrue {
			if len(item.Refs) < 1 {
				return fmt.Errorf("item %s: isTrue=true requires >= 1 ref", item.ID)
			}
			for rIdx, ref := range item.Refs {
				if strings.TrimSpace(ref) == "" {
					return fmt.Errorf("item %s: ref[%d] is empty", item.ID, rIdx)
				}
			}
			trueCounts[item.Difficulty]++
			if item.Category == "person" {
				personTrueCounts[item.Difficulty]++
			}
		} else {
			if len(item.Refs) != 0 {
				return fmt.Errorf("item %s: isTrue=false requires empty refs, got %d", item.ID, len(item.Refs))
			}
			falseCounts[item.Difficulty]++
			if item.Category == "person" {
				personFalseCounts[item.Difficulty]++
			}
		}
	}

	for _, diff := range []string{"easy", "medium", "hard"} {
		if trueCounts[diff] < 10 || falseCounts[diff] < 10 {
			return fmt.Errorf("lang %q difficulty %q has %d true / %d false items, want >= 10 each",
				pack.Lang, diff, trueCounts[diff], falseCounts[diff])
		}
		if personTrueCounts[diff] < 10 || personFalseCounts[diff] < 10 {
			return fmt.Errorf("lang %q person difficulty %q has %d true / %d false items, want >= 10 each",
				pack.Lang, diff, personTrueCounts[diff], personFalseCounts[diff])
		}
	}

	return nil
}

// Meta returns language metadata and item counts for the requested topic (defaulting to people).
func (b *Bank) Meta(lang, topic string) (MetaResponse, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return MetaResponse{}, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	normTopic, err := normalizeTopic(topic)
	if err != nil {
		return MetaResponse{}, err
	}

	topicCounts := map[string]TopicCounts{
		TopicPeople: {Counts: map[string]int{"easy": 0, "medium": 0, "hard": 0}},
		TopicOther:  {Counts: map[string]int{"easy": 0, "medium": 0, "hard": 0}},
	}
	for _, item := range pack.Items {
		t := TopicPeople
		if !matchesTopic(item, TopicPeople) {
			t = TopicOther
		}
		tc := topicCounts[t]
		tc.TotalItems++
		tc.Counts[item.Difficulty]++
		topicCounts[t] = tc
	}

	selected := topicCounts[normTopic]
	selectedCounts := make(map[string]int, len(selected.Counts))
	for k, v := range selected.Counts {
		selectedCounts[k] = v
	}

	topics := make([]string, len(supportedTopics))
	copy(topics, supportedTopics)

	modes := make([]string, len(supportedModes))
	copy(modes, supportedModes)

	return MetaResponse{
		Lang:        pack.Lang,
		Translation: pack.Translation,
		Topic:       normTopic,
		TotalItems:  selected.TotalItems,
		Counts:      selectedCounts,
		Topics:      topics,
		TopicCounts: topicCounts,
		Modes:       modes,
	}, nil
}

// Translation returns the translation name for the given language, or empty if unknown.
func (b *Bank) Translation(lang string) string {
	if pack, ok := b.packs[lang]; ok {
		return pack.Translation
	}
	return ""
}

// PickDeck selects and shuffles a deck of items for the given language, topic, mode, and roundCount.
func (b *Bank) PickDeck(lang, topic, mode string, roundCount int, rng *rand.Rand) ([]Item, error) {
	pack, ok := b.packs[lang]
	if !ok {
		return nil, fmt.Errorf("%w: unsupported lang %q", ErrInvalidInput, lang)
	}
	normTopic, err := normalizeTopic(topic)
	if err != nil {
		return nil, err
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	if roundCount <= 0 {
		roundCount = defaultRoundCount
	}

	topicItems := make([]Item, 0, len(pack.Items))
	for _, item := range pack.Items {
		if matchesTopic(item, normTopic) {
			topicItems = append(topicItems, item)
		}
	}

	byDiff := func(diff string) []Item {
		var out []Item
		for _, item := range topicItems {
			if item.Difficulty == diff {
				out = append(out, item)
			}
		}
		rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
		return out
	}

	switch mode {
	case "ladder":
		totalTarget := min(roundCount, len(topicItems))
		tiers := []string{"easy", "medium", "hard"}
		pools := map[string][]Item{
			"easy":   byDiff("easy"),
			"medium": byDiff("medium"),
			"hard":   byDiff("hard"),
		}
		taken := map[string]int{"easy": 0, "medium": 0, "hard": 0}
		base := totalTarget / len(tiers)
		rem := totalTarget % len(tiers)

		for idx, diff := range tiers {
			want := base
			if idx < rem {
				want++
			}
			taken[diff] = min(want, len(pools[diff]))
		}

		// Backfill if any tier had fewer items than its target.
		selected := taken["easy"] + taken["medium"] + taken["hard"]
		for selected < totalTarget {
			progressed := false
			for _, diff := range tiers {
				if selected >= totalTarget {
					break
				}
				if taken[diff] < len(pools[diff]) {
					taken[diff]++
					selected++
					progressed = true
				}
			}
			if !progressed {
				break
			}
		}

		deck := make([]Item, 0, selected)
		for _, diff := range tiers {
			deck = append(deck, pools[diff][:taken[diff]]...)
		}
		return deck, nil

	case "random":
		pool := make([]Item, len(topicItems))
		copy(pool, topicItems)
		rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		n := min(roundCount, len(pool))
		return pool[:n], nil

	case "easy", "medium", "hard":
		pool := byDiff(mode)
		n := min(roundCount, len(pool))
		return pool[:n], nil

	default:
		return nil, fmt.Errorf("%w: unsupported mode %q", ErrInvalidInput, mode)
	}
}
