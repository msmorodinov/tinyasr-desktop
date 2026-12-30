package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"tinyasr-desktop/internal/asr"
	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/models"
)

func TestPackLifecycle(t *testing.T) {
	dir := t.TempDir()
	dest := models.Path("", dir, "fr")
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	z.Write([]byte("sample"))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	p := pack{int64(b.Len()), fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(b.Bytes()) }))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := p.download(ctx, server.URL, dest, func(int) { cancel() }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	bad := p
	bad.digest = "wrong"
	if err := bad.download(t.Context(), server.URL, dest, func(int) {}); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	files, err := os.ReadDir(filepath.Dir(dest))
	if err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
	progress := 0
	if err := p.download(t.Context(), server.URL, dest, func(n int) { progress = n }); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "sample" || progress != 100 || models.AvailableOrEnglish(dir, "de") != "de" {
		t.Fatal(progress, string(data), err)
	}
	if models.Remove(dir, "fr", "de") == nil || models.Remove(dir, "en", "fr") == nil {
		t.Fatal("removed protected pack")
	}
	if err := models.Remove(dir, "de", "en"); err != nil || models.AvailableOrEnglish(dir, "fr") != "en" {
		t.Fatal(err)
	}
}

// Exercise the actual compressed pack and offline engine without touching user data.
func TestOfficialPack(t *testing.T) {
	if os.Getenv("TINYASR_TEST_DOWNLOAD") != "1" {
		t.Skip("opt in to a real Arabic model download")
	}
	engine := filepath.Join("..", "..", "resources", runtime.GOOS+"-"+runtime.GOARCH)
	if _, err := os.Stat(filepath.Join(engine, "tasr-bin")); err != nil {
		t.Fatal("build the engine first with ./engine/build.sh")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	dir, err := config.Dir()
	if err != nil {
		t.Fatal(err)
	}
	if err := Install(t.Context(), dir, "ar", func(int) {}); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"ar", "ar-EG", "ar-YE"} {
		session, err := asr.Start(engine, code, nil)
		if err != nil {
			t.Fatal(err)
		}
		session.Push(make([]float32, 16000))
		if _, err = session.Finish(); err != nil {
			t.Fatal(code, err)
		}
	}
}
