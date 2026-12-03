package continueverse

import (
	"math"
	"strings"
	"unicode"

	"github.com/user/go-expo-sample/backend/mljudge"
)

// MatchResult holds the local deterministic evaluation of a typed verse continuation.
type MatchResult struct {
	Verdict    string
	Similarity float64
	JudgeTier  string
	WordDiff   []WordDiff
}

// NormalizeText delegates to mljudge.NormalizeText for unified EN/RU/RO normalization.
func NormalizeText(s string) string {
	return mljudge.NormalizeText(s)
}

// EvaluateTypedAnswer compares actual against item.Missing and all item.AcceptedAnswers,
// returning the best MatchResult.
func EvaluateTypedAnswer(item VerseItem, actual string) MatchResult {
	normActual := NormalizeText(actual)
	if normActual == "" {
		return MatchResult{
			Verdict:    "incorrect",
			Similarity: 0,
			JudgeTier:  "fuzzy",
			WordDiff:   BuildWordDiff(item.Missing, actual),
		}
	}

	candidates := make([]string, 0, 1+len(item.AcceptedAnswers))
	candidates = append(candidates, item.Missing)
	candidates = append(candidates, item.AcceptedAnswers...)

	bestSim := -1.0
	bestExpected := item.Missing
	exactMatch := false

	for _, candidate := range candidates {
		normExpected := NormalizeText(candidate)
		if normExpected == "" {
			continue
		}
		if normActual == normExpected {
			bestSim = 1.0
			bestExpected = candidate
			exactMatch = true
			break
		}
		sim := combinedSimilarity(normExpected, normActual)
		if sim > bestSim {
			bestSim = sim
			bestExpected = candidate
		}
	}

	if bestSim < 0 {
		bestSim = 0
	}
	bestSim = math.Round(bestSim*1000) / 1000

	diff := BuildWordDiff(bestExpected, actual)

	if exactMatch {
		return MatchResult{
			Verdict:    "correct",
			Similarity: 1.0,
			JudgeTier:  "exact",
			WordDiff:   diff,
		}
	}

	if bestSim >= 0.85 {
		return MatchResult{
			Verdict:    "correct",
			Similarity: bestSim,
			JudgeTier:  "fuzzy",
			WordDiff:   diff,
		}
	}

	kwRatio := keywordHitRatio(item.Keywords, normActual)
	if bestSim >= 0.55 || (kwRatio >= 0.50 && bestSim >= 0.45) {
		return MatchResult{
			Verdict:    "partial",
			Similarity: bestSim,
			JudgeTier:  "fuzzy",
			WordDiff:   diff,
		}
	}

	return MatchResult{
		Verdict:    "incorrect",
		Similarity: bestSim,
		JudgeTier:  "fuzzy",
		WordDiff:   diff,
	}
}

func combinedSimilarity(normExpected, normActual string) float64 {
	levSim := levenshteinSimilarity(normExpected, normActual)
	wordOverlap := significantWordOverlap(normExpected, normActual)
	blended := 0.6*levSim + 0.4*wordOverlap
	if levSim > blended {
		return levSim
	}
	return blended
}

func levenshteinSimilarity(a, b string) float64 {
	ra := []rune(a)
	rb := []rune(b)
	if len(ra) == 0 && len(rb) == 0 {
		return 1.0
	}
	if len(ra) == 0 || len(rb) == 0 {
		return 0.0
	}
	dist := levenshteinRunes(ra, rb)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	sim := 1.0 - float64(dist)/float64(maxLen)
	if sim < 0 {
		return 0
	}
	return sim
}

func levenshteinRunes(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			curr[j] = m
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

func significantWordOverlap(normExpected, normActual string) float64 {
	expWords := significantWords(normExpected)
	if len(expWords) == 0 {
		return 0
	}
	actWords := strings.Fields(normActual)
	if len(actWords) == 0 {
		return 0
	}
	actSet := make(map[string]bool, len(actWords))
	for _, w := range actWords {
		actSet[w] = true
	}
	hits := 0
	for _, ew := range expWords {
		if actSet[ew] {
			hits++
		}
	}
	return float64(hits) / float64(len(expWords))
}

func significantWords(norm string) []string {
	fields := strings.Fields(norm)
	sig := make([]string, 0, len(fields))
	for _, f := range fields {
		if len([]rune(f)) >= 3 {
			sig = append(sig, f)
		}
	}
	if len(sig) == 0 {
		return fields
	}
	return sig
}

func keywordHitRatio(keywords []string, normActual string) float64 {
	if len(keywords) == 0 || normActual == "" {
		return 0
	}
	actWords := strings.Fields(normActual)
	actSet := make(map[string]bool, len(actWords))
	for _, w := range actWords {
		actSet[w] = true
	}
	hits := 0
	total := 0
	for _, kw := range keywords {
		nkw := NormalizeText(kw)
		if nkw == "" {
			continue
		}
		total++
		if actSet[nkw] || strings.Contains(normActual, nkw) {
			hits++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(hits) / float64(total)
}

// BuildWordDiff produces per-word alignment statuses ("matched", "close", "missed")
// for each word in expected compared against actual.
func BuildWordDiff(expected, actual string) []WordDiff {
	expWords := strings.Fields(expected)
	if len(expWords) == 0 {
		return nil
	}
	actWords := strings.Fields(NormalizeText(actual))
	actCounts := make(map[string]int, len(actWords))
	for _, aw := range actWords {
		actCounts[aw]++
	}

	diff := make([]WordDiff, 0, len(expWords))
	for _, rawWord := range expWords {
		nw := NormalizeText(rawWord)
		status := "missed"
		if nw != "" {
			subWords := strings.Fields(nw)
			allMatched := len(subWords) > 0
			for _, sw := range subWords {
				if actCounts[sw] <= 0 {
					allMatched = false
					break
				}
			}
			if allMatched {
				status = "matched"
				for _, sw := range subWords {
					actCounts[sw]--
				}
			} else {
				for _, aw := range actWords {
					if actCounts[aw] > 0 && levenshteinSimilarity(nw, aw) >= 0.70 {
						status = "close"
						actCounts[aw]--
						break
					}
				}
			}
		}
		diff = append(diff, WordDiff{
			Word:   rawWord,
			Status: status,
		})
	}
	return diff
}

// BuildHintMask masks each word in missing to its first letter followed by underscores,
// preserving punctuation and whitespace.
func BuildHintMask(missing string) string {
	var b strings.Builder
	b.Grow(len(missing))
	inWord := false
	for _, r := range missing {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				b.WriteRune(r)
				inWord = true
			} else {
				b.WriteByte('_')
			}
		} else {
			inWord = false
			b.WriteRune(r)
		}
	}
	return b.String()
}
