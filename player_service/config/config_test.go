package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":8888")
	c, err := LoadConfig("../config.yaml")
	if err != nil || c.HttpAddr != ":8888" || c.DatabaseUrl == "" {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bad.yaml")
	if _, err = LoadConfig(path); err == nil {
		t.Fatal("missing file")
	}
	if err = os.WriteFile(path, []byte("unknown: true"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = LoadConfig(path); err == nil {
		t.Fatal("unknown field")
	}
}
