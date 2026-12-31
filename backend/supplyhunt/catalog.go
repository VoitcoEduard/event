package supplyhunt

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/user/go-expo-sample/backend/models"
)

const (
	ExpectedFileSHA256   = "0db54ad376939e9424068c5f42135f298bca3885df1e84d650a1f710a2a59b25"
	ExpectedByCodeSHA256 = "fca3dc9ed3accab24cac3bd5b58f9e2bfe586925ce547995aea26aa6579b1b74"
)

//go:embed data/codes-map.json
var rawCodesMap []byte

//go:embed data/default-questions.json
var rawDefaultQuestions []byte

var GarrisonRoles = []string{
	"Плотник",
	"Певчий",
	"Страж",
	"Повар",
	"Гонец",
	"Земледелец",
	"Врачеватель",
	"Писчий",
	"Пастырь",
	"Кормчий",
}

type Card struct {
	Code         string `json:"code"`
	Category     string `json:"category"`
	IsValid      bool   `json:"isValid"`
	Reference    string `json:"reference"`
	Text         string `json:"text"`
	PrintPage    int    `json:"printPage"`
	PrintSlot    string `json:"printSlot"`
	SourceID     string `json:"sourceId,omitempty"`
	OriginalText string `json:"originalText,omitempty"`
	FlawedWord   string `json:"flawedWord,omitempty"`
	OriginalWord string `json:"originalWord,omitempty"`
	Difficulty   string `json:"difficulty,omitempty"`
}

type CatalogMeta struct {
	Game         string         `json:"game"`
	FrozenAt     string         `json:"frozenAt"`
	Layout       string         `json:"layout"`
	TotalCards   int            `json:"totalCards"`
	Counts       map[string]int `json:"counts"`
	SHA256ByCode string         `json:"sha256ByCode"`
	FileSHA256   string         `json:"fileSha256"`
}

type codesMapFile struct {
	Game         string          `json:"game"`
	FrozenAt     string          `json:"frozenAt"`
	Layout       string          `json:"layout"`
	TotalCards   int             `json:"totalCards"`
	Counts       map[string]int  `json:"counts"`
	SHA256ByCode string          `json:"sha256ByCode"`
	Codes        map[string]Card `json:"codes"`
}

var (
	loadOnce  sync.Once
	cardsByID map[string]Card
	metaCache CatalogMeta
	questions []models.QuizQuestion
	loadErr   error
)

func ensureLoaded() {
	loadOnce.Do(func() {
		sum := sha256.Sum256(rawCodesMap)
		fileHex := hex.EncodeToString(sum[:])
		if fileHex != ExpectedFileSHA256 {
			loadErr = fmt.Errorf("codes-map.json sha256 mismatch: got %s, want %s", fileHex, ExpectedFileSHA256)
			return
		}
		var parsed codesMapFile
		if err := json.Unmarshal(rawCodesMap, &parsed); err != nil {
			loadErr = fmt.Errorf("decode codes-map.json: %w", err)
			return
		}
		if parsed.SHA256ByCode != ExpectedByCodeSHA256 {
			loadErr = fmt.Errorf("codes-map.json sha256ByCode mismatch: got %s, want %s", parsed.SHA256ByCode, ExpectedByCodeSHA256)
			return
		}
		cardsByID = make(map[string]Card, len(parsed.Codes))
		for code, card := range parsed.Codes {
			norm := NormalizeCode(code)
			card.Code = norm
			cardsByID[norm] = card
		}
		metaCache = CatalogMeta{
			Game:         parsed.Game,
			FrozenAt:     parsed.FrozenAt,
			Layout:       parsed.Layout,
			TotalCards:   len(cardsByID),
			Counts:       parsed.Counts,
			SHA256ByCode: parsed.SHA256ByCode,
			FileSHA256:   fileHex,
		}
		if err := json.Unmarshal(rawDefaultQuestions, &questions); err != nil {
			loadErr = fmt.Errorf("decode default-questions.json: %w", err)
			return
		}
	})
}

func NormalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func Lookup(code string) (Card, bool, error) {
	ensureLoaded()
	if loadErr != nil {
		return Card{}, false, loadErr
	}
	card, ok := cardsByID[NormalizeCode(code)]
	return card, ok, nil
}

func Meta() (CatalogMeta, error) {
	ensureLoaded()
	if loadErr != nil {
		return CatalogMeta{}, loadErr
	}
	return metaCache, nil
}

func DefaultQuestions(limit int) ([]models.QuizQuestion, error) {
	ensureLoaded()
	if loadErr != nil {
		return nil, loadErr
	}
	n := len(questions)
	if limit > 0 && limit < n {
		n = limit
	}
	out := make([]models.QuizQuestion, n)
	for i := 0; i < n; i++ {
		q := questions[i]
		q.Answers = append([]string(nil), q.Answers...)
		out[i] = q
	}
	return out, nil
}

func DefaultRoleSchedule() []models.SupplyHuntRoleRule {
	return []models.SupplyHuntRoleRule{
		{ID: "r1", FromQuestion: 1, ToQuestion: 6, Roles: []string{"Плотник", "Певчий"}},
		{ID: "r2", FromQuestion: 7, ToQuestion: 12, Roles: []string{"Страж", "Повар"}},
		{ID: "r3", FromQuestion: 13, ToQuestion: 18, Roles: []string{"Гонец", "Земледелец"}},
		{ID: "r4", FromQuestion: 19, ToQuestion: 24, Roles: []string{"Врачеватель", "Писчий"}},
		{ID: "r5", FromQuestion: 25, ToQuestion: 30, Roles: []string{"Пастырь", "Кормчий"}},
		{ID: "r6", FromQuestion: 31, ToQuestion: 36, Roles: []string{"Плотник", "Врачеватель"}},
		{ID: "r7", FromQuestion: 37, ToQuestion: 42, Roles: []string{"Повар", "Страж"}},
		{ID: "r8", FromQuestion: 43, ToQuestion: 48, Roles: []string{"Певчий", "Гонец"}},
		{ID: "r9", FromQuestion: 49, ToQuestion: 54, Roles: []string{"Земледелец", "Пастырь"}},
		{ID: "r10", FromQuestion: 55, ToQuestion: 60, Roles: []string{"Писчий", "Кормчий"}},
		{ID: "r11", FromQuestion: 61, ToQuestion: 0, Roles: []string{"Все должности"}, Label: "Все должности"},
	}
}

func DefaultState() models.SupplyHuntState {
	return models.SupplyHuntState{
		Scoring: models.SupplyHuntScoring{
			ValidPoints:      20,
			DistortedPenalty: 1,
			QuotePenalty:     0,
			AllowNegative:    false,
		},
		RoleSchedule:  DefaultRoleSchedule(),
		ProjectorMode: models.SupplyHuntProjectorQuiz,
		Scans:         []models.SupplyHuntScan{},
	}
}

// DefaultModuleData builds ready-to-play module data for a newly created supply_hunt module.
func DefaultModuleData() (map[string]any, error) {
	qs, err := DefaultQuestions(60)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"questions":   qs,
		"autoAdvance": true,
		"supplyHunt":  DefaultState(),
	}, nil
}
