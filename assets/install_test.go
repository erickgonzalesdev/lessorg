package assets

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestInstallWritesMissingFilesAndLeavesExistingOnes(t *testing.T) {
	styles := fstest.MapFS{"design/base.css": {Data: []byte("body{}")}, "design/tokens.css": {Data: []byte(":root{}")}}
	extra := fstest.MapFS{
		"static/fonts/geist.woff2": {Data: []byte("font")},
		"static/js/outline.js":     {Data: []byte("ok")},
	}
	dir := t.TempDir()
	if err := Install(dir, styles, extra); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "static", "css", "base.css")); err != nil || string(got) != "body{}" {
		t.Fatalf("css %q %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "static", "css", "base.css"), []byte("local"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Install(dir, styles, extra); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "static", "css", "base.css")); err != nil || string(got) != "local" {
		t.Fatalf("css rewritten %q %v", got, err)
	}
}
