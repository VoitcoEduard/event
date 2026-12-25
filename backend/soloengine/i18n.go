package soloengine

import "strings"

// LocalizedMessages maps language code -> message key -> localized string.
type LocalizedMessages map[string]map[string]string

// Lookup returns the localized string for lang and key, normalizing lang and falling back to "en".
func (m LocalizedMessages) Lookup(lang, key string) string {
	if len(m) == 0 {
		return ""
	}
	norm := strings.ToLower(strings.TrimSpace(lang))
	if byLang, ok := m[norm]; ok {
		if msg, ok := byLang[key]; ok {
			return msg
		}
	}
	if en, ok := m["en"]; ok {
		return en[key]
	}
	return ""
}
