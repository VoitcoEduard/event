package truename

import (
	"errors"
	"strings"
	"testing"
)

func TestLoadDefaultBank(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatalf("LoadDefaultBank() failed: %v", err)
	}

	for _, lang := range []string{"en", "ru", "ro"} {
		meta, err := bank.Meta(lang, "")
		if err != nil {
			t.Fatalf("Meta(%q, \"\") failed: %v", lang, err)
		}
		if meta.Topic != TopicPeople {
			t.Fatalf("lang %q default topic = %q, want %q", lang, meta.Topic, TopicPeople)
		}
		if meta.TotalItems != 60 {
			t.Fatalf("lang %q people totalItems = %d, want 60", lang, meta.TotalItems)
		}
		if meta.Counts["easy"] != 20 || meta.Counts["medium"] != 20 || meta.Counts["hard"] != 20 {
			t.Fatalf("lang %q unexpected people difficulty counts: %+v", lang, meta.Counts)
		}

		otherMeta, err := bank.Meta(lang, TopicOther)
		if err != nil {
			t.Fatalf("Meta(%q, %q) failed: %v", lang, TopicOther, err)
		}
		if otherMeta.Topic != TopicOther || otherMeta.TotalItems != 36 {
			t.Fatalf("lang %q other meta = %+v, want topic=other totalItems=36", lang, otherMeta)
		}
		if otherMeta.Counts["easy"] != 12 || otherMeta.Counts["medium"] != 12 || otherMeta.Counts["hard"] != 12 {
			t.Fatalf("lang %q unexpected other difficulty counts: %+v", lang, otherMeta.Counts)
		}
		if len(meta.Topics) != 2 || meta.TopicCounts[TopicPeople].TotalItems != 60 || meta.TopicCounts[TopicOther].TotalItems != 36 {
			t.Fatalf("lang %q unexpected topicCounts: %+v", lang, meta.TopicCounts)
		}

		// Verify balanced true/false per (topic, difficulty) and unique case-insensitive names.
		pack := bank.packs[lang]
		seenNames := make(map[string]bool)
		trueByTopicDiff := map[string]map[string]int{
			TopicPeople: {},
			TopicOther:  {},
		}
		falseByTopicDiff := map[string]map[string]int{
			TopicPeople: {},
			TopicOther:  {},
		}
		for _, item := range pack.Items {
			key := strings.ToLower(strings.TrimSpace(item.Name))
			if seenNames[key] {
				t.Fatalf("lang %q duplicate case-insensitive name %q", lang, item.Name)
			}
			seenNames[key] = true
			topic := TopicPeople
			if item.Category != "person" {
				topic = TopicOther
			}
			if item.IsTrue {
				trueByTopicDiff[topic][item.Difficulty]++
			} else {
				falseByTopicDiff[topic][item.Difficulty]++
			}
		}
		for _, topic := range []string{TopicPeople, TopicOther} {
			for _, diff := range []string{"easy", "medium", "hard"} {
				if trueByTopicDiff[topic][diff] != falseByTopicDiff[topic][diff] {
					t.Fatalf("lang %q topic %q difficulty %q unbalanced: true=%d false=%d",
						lang, topic, diff, trueByTopicDiff[topic][diff], falseByTopicDiff[topic][diff])
				}
			}
		}

		for _, mode := range []string{"ladder", "random", "easy", "medium", "hard"} {
			peopleDeck, err := bank.PickDeck(lang, TopicPeople, mode, 12, nil)
			if err != nil || len(peopleDeck) != 12 {
				t.Fatalf("PickDeck(%q, people, %q, 12) = (%d, %v), want 12", lang, mode, len(peopleDeck), err)
			}
			for _, item := range peopleDeck {
				if item.Category != "person" {
					t.Fatalf("PickDeck(%q, people, %q) leaked non-person item %q (%s)", lang, mode, item.ID, item.Category)
				}
			}

			otherDeck, err := bank.PickDeck(lang, TopicOther, mode, 12, nil)
			if err != nil || len(otherDeck) != 12 {
				t.Fatalf("PickDeck(%q, other, %q, 12) = (%d, %v), want 12", lang, mode, len(otherDeck), err)
			}
			for _, item := range otherDeck {
				if item.Category == "person" {
					t.Fatalf("PickDeck(%q, other, %q) leaked person item %q", lang, mode, item.ID)
				}
			}
		}

		// Empty topic defaults to people.
		defaultDeck, err := bank.PickDeck(lang, "", "random", 12, nil)
		if err != nil || len(defaultDeck) != 12 {
			t.Fatalf("PickDeck(%q, \"\", random, 12) = (%d, %v), want 12", lang, len(defaultDeck), err)
		}
		for _, item := range defaultDeck {
			if item.Category != "person" {
				t.Fatalf("default topic leaked non-person item %q (%s)", item.ID, item.Category)
			}
		}

		// Clamping check when roundCount exceeds available items.
		clamped, err := bank.PickDeck(lang, TopicPeople, "easy", 999, nil)
		if err != nil || len(clamped) != meta.Counts["easy"] {
			t.Fatalf("PickDeck(%q, people, easy, 999) = (%d, %v), want %d", lang, len(clamped), err, meta.Counts["easy"])
		}
	}

	// Invalid topic rejections.
	if _, err := bank.Meta("en", "bogus"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Meta invalid topic: got %v, want ErrInvalidInput", err)
	}
	if _, err := bank.PickDeck("en", "bogus", "random", 12, nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("PickDeck invalid topic: got %v, want ErrInvalidInput", err)
	}
}
