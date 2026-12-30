// Package models resolves speech languages to bundled or user-installed packs.
// The catalog is compiled into the app so listing and switching work offline.
package models

import (
	"errors"
	"os"
	"path/filepath"
)

const bundled = "en-ru-uk"

type pack struct {
	size   int64
	digest string
}

func Bundled(code string) bool { return packs[code] == bundled }

func Path(engine, dir, code string) string {
	id := packs[code]
	if id == "" {
		return ""
	}
	if Bundled(code) {
		dir = engine
	}
	return filepath.Join(dir, "models", id+".tzf")
}

func Installed(dir, code string) bool {
	if Bundled(code) {
		return true
	}
	info, err := os.Stat(Path("", dir, code))
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func AvailableOrEnglish(dir, code string) string {
	if Installed(dir, code) {
		return code
	}
	return "en"
}

func SamePack(a, b string) bool { return packs[a] != "" && packs[a] == packs[b] }
func DownloadInfo(code string) (url string, size int64, digest string) {
	id := packs[code]
	p := catalog[id]
	if p.size == 0 {
		return "", 0, ""
	}
	return baseURL + id + ".tzf.gz", p.size, p.digest
}

func Remove(dir, code, active string) error {
	if packs[code] == "" || Bundled(code) || SamePack(active, code) {
		return errors.New("cannot remove a bundled or active language pack")
	}
	return os.Remove(Path("", dir, code))
}
