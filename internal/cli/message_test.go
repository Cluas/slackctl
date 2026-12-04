package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadBlocksInline(t *testing.T) {
	got, err := readBlocks(`[{"type":"divider"}]`)
	if err != nil || got != `[{"type":"divider"}]` {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadBlocksFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(p, []byte(`[]`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readBlocks("@" + p)
	if err != nil || got != `[]` {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadBlocksRejectsNonArray(t *testing.T) {
	for _, v := range []string{`{"type":"divider"}`, `not json`, `null`, ``} {
		if _, err := readBlocks(v); err == nil {
			t.Fatalf("expected error for %q", v)
		}
	}
}
