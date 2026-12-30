package config

import (
	"cmp"
	"os"
)

// DefaultLang — язык речи, пока его не выбрали: язык системы, если движок его знает.
func DefaultLang() string {
	locale := cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG"))
	if len(locale) >= 2 && (locale[:2] == "ru" || locale[:2] == "uk") {
		return locale[:2]
	}
	return "en"
}

const configFolder = "tinyasr-desktop"
const defaultMode = ModeNormal
