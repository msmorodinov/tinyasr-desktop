package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/models"
)

func TestLanguageView(t *testing.T) {
	a := &app{dir: t.TempDir(), panel: newPanel(config.Config{Lang: "en"})}
	m := &a.panel.languages
	m.open.Set(true)
	m.query.Set("german")
	view := ui.NewTester(a.languageView, panelW, 520)
	defer view.Close()
	view.Frame()
	if view.HasText("Install 32 MB") || found(view, "Use German") || view.HasText("French") {
		t.Fatal(view.Texts())
	}
	path := models.Path("", a.dir, "de")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("pack"), 0600); err != nil {
		t.Fatal(err)
	}
	m.revision.Set(1)
	view.Frame()
	if err := view.Click("Use German"); err != nil {
		t.Fatal(err, view.Texts())
	}
	view.Frame()
	if a.panel.lang.Peek() != "de" || m.open.Peek() {
		t.Fatal(view.Texts())
	}
	m.query.Set("french")
	view.Frame()
	if view.HasText("Remove") || !found(view, "Use French") {
		t.Fatal(view.Texts())
	}
	a.panel.lang.Set("en")
	view.Frame()
	if err := view.Click("Remove"); err != nil {
		t.Fatal(err, view.Texts())
	}
	view.Frame()
	if !view.HasText("fr, de") || !models.Installed(a.dir, "de") {
		t.Fatal(view.Texts())
	}
	if err := view.Click("Remove pack"); err != nil {
		t.Fatal(err, view.Texts())
	}
	view.Frame()
	if models.Installed(a.dir, "de") || view.HasText("Install 32 MB") || found(view, "Use German") {
		t.Fatal(view.Texts())
	}
}

func found(view *ui.Tester, label string) bool {
	_, ok := view.Find(label)
	return ok
}
