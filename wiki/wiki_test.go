package wiki

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDirectoryPrefersOrgDirThenVolume(t *testing.T) {
	t.Setenv("ORG_DIR", "")
	t.Setenv("RAILWAY_VOLUME_MOUNT_PATH", "")
	if Directory() != "storage/org" {
		t.Fatalf("directory %s", Directory())
	}
	t.Setenv("RAILWAY_VOLUME_MOUNT_PATH", "/data")
	if Directory() != "/data" {
		t.Fatalf("volume %s", Directory())
	}
	t.Setenv("ORG_DIR", "/wiki")
	if Directory() != "/wiki" {
		t.Fatalf("override %s", Directory())
	}
}

func TestPrepareSeedsOnceAndKeepsTheKey(t *testing.T) {
	t.Setenv("APP_KEY", "")
	dir := t.TempDir()
	sample := fstest.MapFS{"storage/org/notes.org": {Data: []byte("* Notes\n")}}
	if err := Prepare(dir, sample); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "notes.org")); err != nil || string(got) != "* Notes\n" {
		t.Fatalf("notes %q %v", got, err)
	}
	key := os.Getenv("APP_KEY")
	if !strings.HasPrefix(key, "base64:") {
		t.Fatalf("key %q", key)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.org"), []byte("* Edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_KEY", "")
	if err := Prepare(dir, sample); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "notes.org")); err != nil || string(got) != "* Edited\n" {
		t.Fatalf("reseeded %q %v", got, err)
	}
	if os.Getenv("APP_KEY") != key {
		t.Fatal("key changed")
	}
	if err := os.Remove(filepath.Join(dir, "notes.org")); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(dir, sample); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.org")); !os.IsNotExist(err) {
		t.Fatal("deleted heading came back")
	}
}

func TestPrepareLeavesANestedWikiAlone(t *testing.T) {
	t.Setenv("APP_KEY", "base64:already")
	dir := t.TempDir()
	nested := filepath.Join(dir, "notes")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "page.org"), []byte("* Page\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sample := fstest.MapFS{"storage/org/notes.org": {Data: []byte("* Sample\n")}}
	if err := Prepare(dir, sample); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.org")); !os.IsNotExist(err) {
		t.Fatal("sample was copied over a nested wiki")
	}
}

func TestPrepareLeavesAnExistingKey(t *testing.T) {
	t.Setenv("APP_KEY", "base64:already")
	dir := t.TempDir()
	if err := Prepare(dir, fstest.MapFS{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, keyName)); !os.IsNotExist(err) {
		t.Fatal("wrote a key beside an existing one")
	}
}
