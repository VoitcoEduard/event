package biblepack

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Book describes a single canonical Protestant-canon Bible book.
type Book struct {
	ID        string            `json:"id"`
	Testament string            `json:"testament"`
	Names     map[string]string `json:"names"`
}

// OrderedBook is a Book annotated with its 0-based orderIndex and 1-based canonicalNumber in a deck.
type OrderedBook struct {
	Book
	OrderIndex      int `json:"orderIndex"`
	CanonicalNumber int `json:"canonicalNumber"`
}

type booksCatalog struct {
	OTIDs        []string `json:"otIds"`
	NTWesternIDs []string `json:"ntWesternIds"`
	NTSynodalIDs []string `json:"ntSynodalIds"`
	Books        []Book   `json:"books"`
}

var defaultCatalog = mustLoadBooksCatalog()

func mustLoadBooksCatalog() booksCatalog {
	raw, err := booksFS.ReadFile("data/books.json")
	if err != nil {
		panic(fmt.Sprintf("read embedded books.json: %v", err))
	}
	var cat booksCatalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		panic(fmt.Sprintf("decode embedded books.json: %v", err))
	}
	return cat
}

// OrderVariantForLocale returns "synodal" for Russian and "western" for other locales.
func OrderVariantForLocale(lang string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "ru") {
		return "synodal"
	}
	return "western"
}

// OrderedBooks returns the ordered slice of Bible books for scope ("all", "ot", "nt") and orderVariant ("western", "synodal").
func OrderedBooks(scope, orderVariant string) ([]OrderedBook, error) {
	byID := make(map[string]Book, len(defaultCatalog.Books))
	for _, b := range defaultCatalog.Books {
		byID[b.ID] = b
	}

	ntIDs := defaultCatalog.NTWesternIDs
	if orderVariant == "synodal" {
		ntIDs = defaultCatalog.NTSynodalIDs
	}

	var ids []string
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "", "all":
		ids = make([]string, 0, len(defaultCatalog.OTIDs)+len(ntIDs))
		ids = append(ids, defaultCatalog.OTIDs...)
		ids = append(ids, ntIDs...)
	case "ot":
		ids = append(ids, defaultCatalog.OTIDs...)
	case "nt":
		ids = append(ids, ntIDs...)
	default:
		return nil, fmt.Errorf("unsupported bible scope %q", scope)
	}

	out := make([]OrderedBook, 0, len(ids))
	for idx, id := range ids {
		b, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("missing book id %q in catalog", id)
		}
		out = append(out, OrderedBook{
			Book:            b,
			OrderIndex:      idx,
			CanonicalNumber: idx + 1,
		})
	}
	return out, nil
}

// BookName returns the localized name of a book, falling back to English.
func BookName(b Book, lang string) string {
	short := strings.ToLower(strings.TrimSpace(lang))
	if len(short) > 2 {
		short = short[:2]
	}
	if name, ok := b.Names[short]; ok && name != "" {
		return name
	}
	return b.Names["en"]
}
