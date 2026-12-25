package postgres

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoadEmbeddedMigrations(t *testing.T) {
	migrations, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatalf("loadMigrations(migrationFiles): %v", err)
	}
	if len(migrations) != int(schemaVersion) {
		t.Fatalf("got %d migrations, want %d", len(migrations), schemaVersion)
	}
	for i, m := range migrations {
		wantVersion := int64(i + 1)
		if m.version != wantVersion {
			t.Fatalf("migration[%d] version = %d, want %d", i, m.version, wantVersion)
		}
		if strings.Contains(m.upSQL, "+goose") {
			t.Fatalf("migration %s still contains goose markers", m.name)
		}
		if strings.Contains(m.upSQL, "dynamic_cards") {
			t.Fatalf("migration %s still contains removed dynamic_cards table", m.name)
		}
	}
}

func TestLoadMigrationsRejectsInvalidFiles(t *testing.T) {
	cases := []struct {
		name  string
		files fstest.MapFS
	}{
		{
			name: "duplicate version",
			files: fstest.MapFS{
				"migrations/00001_a.sql": {Data: []byte("SELECT 1;")},
				"migrations/00001_b.sql": {Data: []byte("SELECT 2;")},
			},
		},
		{
			name: "missing underscore",
			files: fstest.MapFS{
				"migrations/00001.sql": {Data: []byte("SELECT 1;")},
			},
		},
		{
			name: "empty file",
			files: fstest.MapFS{
				"migrations/00001_empty.sql": {Data: []byte("   \n\t  ")},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := loadMigrations(tc.files); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
