package config

import "testing"

func TestLocalDefaults(t *testing.T) {
	c, err := Load(t.TempDir())
	if err != nil || c.Lang != "ru" || c.Mode != ModePreview || len(c.Keys) != 1 || c.Keys[0] != 54 {
		t.Fatalf("%+v %v", c, err)
	}
}
