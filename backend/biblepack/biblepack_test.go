package biblepack

import (
	"bytes"
	"compress/gzip"
	"testing"
	"testing/fstest"
)

func TestLoadPacksFromFS_PlainAndGzip(t *testing.T) {
	type samplePack struct {
		Lang  string `json:"lang"`
		Value int    `json:"value"`
	}

	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	_, _ = zw.Write([]byte(`{"lang":"ru","value":42}`))
	_ = zw.Close()

	fsys := fstest.MapFS{
		"data/en.json":    {Data: []byte(`{"lang":"en","value":10}`)},
		"data/ru.json.gz": {Data: gzBuf.Bytes()},
	}

	packs, err := LoadPacksFromFS(
		fsys,
		"data/*.json*",
		func(p *samplePack) string { return p.Lang },
		nil,
	)
	if err != nil {
		t.Fatalf("LoadPacksFromFS failed: %v", err)
	}
	if packs["en"].Value != 10 || packs["ru"].Value != 42 {
		t.Fatalf("unexpected pack values: en=%+v ru=%+v", packs["en"], packs["ru"])
	}
}

func TestOrderedBooks_WesternAndSynodal(t *testing.T) {
	allW, err := OrderedBooks("all", "western")
	if err != nil {
		t.Fatal(err)
	}
	if len(allW) != 66 {
		t.Fatalf("want 66 books, got %d", len(allW))
	}
	if allW[0].ID != "gen" || allW[len(allW)-1].ID != "rev" {
		t.Fatalf("unexpected bounds: %s .. %s", allW[0].ID, allW[len(allW)-1].ID)
	}

	ot, err := OrderedBooks("ot", "western")
	if err != nil || len(ot) != 39 {
		t.Fatalf("ot len=%d err=%v", len(ot), err)
	}

	ntW, err := OrderedBooks("nt", "western")
	if err != nil || len(ntW) != 27 {
		t.Fatalf("ntW len=%d err=%v", len(ntW), err)
	}
	if ntW[5].ID != "rom" {
		t.Fatalf("western nt[5] = %s, want rom", ntW[5].ID)
	}

	ntS, err := OrderedBooks("nt", "synodal")
	if err != nil || len(ntS) != 27 {
		t.Fatalf("ntS len=%d err=%v", len(ntS), err)
	}
	if ntS[5].ID != "jas" {
		t.Fatalf("synodal nt[5] = %s, want jas", ntS[5].ID)
	}
}
