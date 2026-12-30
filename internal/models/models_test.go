package models

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
)

func TestCatalog(t *testing.T) {
	for code, name := range Languages {
		if name == "" || packs[code] == "" {
			t.Fatal(code)
		}
		if Bundled(code) {
			continue
		}
		p := catalog[packs[code]]
		sum, err := hex.DecodeString(p.digest)
		if err != nil || len(sum) != sha256.Size || p.size <= 0 {
			t.Fatal(code, p)
		}
	}
	if Path("app", "user", "en") != filepath.Join("app", "models", "en-ru-uk.tzf") || Path("app", "user", "../bad") != "" {
		t.Fatal("invalid resolution")
	}
}
