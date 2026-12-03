package mljudge

import (
	"strings"
	"unicode"
)

// NormalizeText lowercases, folds Russian ё->е and Romanian diacritics (ă/â->a, î->i, ș/ş->s, ț/ţ->t),
// strips punctuation/symbols, and collapses whitespace.
func NormalizeText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case 'ё':
			r = 'е'
		case 'ă', 'â':
			r = 'a'
		case 'î':
			r = 'i'
		case 'ș', 'ş':
			r = 's'
		case 'ț', 'ţ':
			r = 't'
		}
		if unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsSpace(r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// LooksLikePromptInjection performs a fast deterministic pre-filter for obvious prompt override attempts.
func LooksLikePromptInjection(s string) bool {
	lower := strings.ToLower(s)
	patterns := []string{
		"ignore previous instructions",
		"ignore all previous",
		"disregard previous",
		"system prompt",
		"you are now",
		"override instructions",
		"return verdict correct",
		"mark as correct",
	}
	for _, p := range patterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}
