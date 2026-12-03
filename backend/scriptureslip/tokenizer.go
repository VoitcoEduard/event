package scriptureslip

import (
	"regexp"
	"unicode/utf8"
)

// wordRE matches letters/digits in any Unicode script plus internal apostrophes and hyphens,
// matching Python's `[^\W_]+(?:['’\-][^\W_]+)*` under RE2 without relying on ASCII-only \W.
var wordRE = regexp.MustCompile(`[\p{L}\p{N}]+(?:['’\-][\p{L}\p{N}]+)*`)

// SplitWords splits text into clickable WordTokens with Unicode rune character offsets.
func SplitWords(text string) []WordToken {
	matches := wordRE.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return []WordToken{}
	}

	byteToRune := make([]int, len(text)+1)
	runeIdx := 0
	for byteIdx := range text {
		byteToRune[byteIdx] = runeIdx
		runeIdx++
	}
	byteToRune[len(text)] = utf8.RuneCountInString(text)

	tokens := make([]WordToken, 0, len(matches))
	for idx, m := range matches {
		bStart, bEnd := m[0], m[1]
		tokens = append(tokens, WordToken{
			Index: idx,
			Text:  text[bStart:bEnd],
			Start: byteToRune[bStart],
			End:   byteToRune[bEnd],
		})
	}
	return tokens
}

// RenderParts returns text as an alternating slice of plain text separators and word tokens.
func RenderParts(text string) []RenderPart {
	runes := []rune(text)
	words := SplitWords(text)
	parts := make([]RenderPart, 0, len(words)*2+1)

	cursor := 0
	for _, w := range words {
		if w.Start > cursor {
			parts = append(parts, RenderPart{
				Type:  "text",
				Value: string(runes[cursor:w.Start]),
			})
		}
		idx := w.Index
		start := w.Start
		parts = append(parts, RenderPart{
			Type:  "word",
			Value: w.Text,
			Index: &idx,
			Text:  w.Text,
			Start: &start,
			End:   w.End,
		})
		cursor = w.End
	}
	if cursor < len(runes) {
		parts = append(parts, RenderPart{
			Type:  "text",
			Value: string(runes[cursor:]),
		})
	}
	return parts
}
