package biblepack

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// ExpectedTranslations maps supported language codes to their canonical display translation names.
var ExpectedTranslations = map[string]string{
	"en": "KJV",
	"ru": "Синодальный",
	"ro": "Cornilescu",
}

// CanonicalTranslation returns the canonical translation label for lang.
func CanonicalTranslation(lang string) (string, bool) {
	t, ok := ExpectedTranslations[strings.TrimSpace(lang)]
	return t, ok
}

//go:embed data/books.json
var booksFS embed.FS

// LoadPacksFromFS loads and validates all .json and .json.gz packs matching pattern in fsys.
func LoadPacksFromFS[P any](
	fsys fs.FS,
	pattern string,
	getLang func(*P) string,
	validate func(*P) error,
) (map[string]*P, error) {
	matches, err := fs.Glob(fsys, pattern)
	if err != nil {
		return nil, fmt.Errorf("glob packs %q: %w", pattern, err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no packs found matching %q", pattern)
	}
	sort.Strings(matches)

	packs := make(map[string]*P, len(matches))
	for _, path := range matches {
		raw, err := readPackBytes(fsys, path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		var pack P
		if err := json.Unmarshal(raw, &pack); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		if validate != nil {
			if err := validate(&pack); err != nil {
				return nil, fmt.Errorf("validate %s: %w", path, err)
			}
		}
		lang := getLang(&pack)
		if _, exists := packs[lang]; exists {
			return nil, fmt.Errorf("duplicate language pack %q", lang)
		}
		packs[lang] = &pack
	}
	return packs, nil
}

func readPackBytes(fsys fs.FS, path string) ([]byte, error) {
	f, err := fsys.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if strings.EqualFold(filepath.Ext(path), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return nil, fmt.Errorf("gzip reader: %w", err)
		}
		defer gz.Close()
		return io.ReadAll(gz)
	}
	return io.ReadAll(f)
}
