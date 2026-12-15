package feature

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

const notes = `* Alpha :nav:
:PROPERTIES:
:CUSTOM_ID: alpha
:END:

The alpha text mentions serif type.

** Beta unique
:PROPERTIES:
:CUSTOM_ID: beta
:END:

Child words.

* Gamma
:PROPERTIES:
:CUSTOM_ID: gamma
:END:
`

func TestOutlineReadTagsAndEdit(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.org"), []byte(notes), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORG_DIR", dir)
	client := laraveltest.New(t, bootstrap.Options())

	client.Get("/").AssertOK().AssertSee("Alpha").AssertSee("Beta unique").AssertSee("Gamma")
	client.Get("/?q=serif").AssertOK().AssertSee("Alpha").AssertDontSee("Gamma")
	client.Get("/z/alpha").AssertOK().AssertSee("Beta unique").AssertSee("serif type").AssertSee("Gamma")
	client.Get("/z/missing").AssertNotFound()
	client.Get("/read/alpha").AssertOK().AssertSee("serif type").AssertSee("Beta unique")
	client.Get("/tags").AssertOK().AssertSee("nav")
	client.Get("/tags/nav").AssertOK().AssertSee("Alpha")
	client.Get("/tags/missing").AssertNotFound()
	client.Get("/up").AssertOK()

	client.Post("/nodes/alpha/toggle", url.Values{"depth": {"0"}, "q": {""}, "zoom": {""}}).
		AssertOK().
		AssertSee("Alpha").
		AssertDontSee("Beta unique")

	client.Get("/edit/alpha").AssertOK().AssertSee("** Beta unique").AssertSee("Child words.")
	client.Get("/new").AssertOK().AssertSee("Org source")

	client.Post("/new", url.Values{"source": {"no heading here"}}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("Start with a heading")

	client.Post("/edit/alpha", url.Values{"source": {"* Alpha :nav:\n:PROPERTIES:\n:CUSTOM_ID: alpha\n:END:\n\nEdited alpha text.\n\n** Beta unique\n:PROPERTIES:\n:CUSTOM_ID: beta\n:END:\n\nChild words.\n"}}).
		AssertOK().
		AssertSee("Edited alpha text.")

	client.Post("/new", url.Values{"parent": {"alpha"}, "source": {"* Nested :nav:\n\nHello nested.\n\n** Deeper\n\nUnder the new heading.\n"}}).
		AssertOK().
		AssertSee("Nested").
		AssertSee("Deeper")

	saved, err := os.ReadFile(filepath.Join(dir, "notes.org"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(saved)
	if !strings.Contains(text, "Edited alpha text.") || !strings.Contains(text, "** Nested") || !strings.Contains(text, "*** Deeper") || !strings.Contains(text, "Child words.") {
		t.Fatalf("file:\n%s", text)
	}
}

func TestDeeperLevelStartsClosed(t *testing.T) {
	const tree = `* Top
:PROPERTIES:
:CUSTOM_ID: top
:END:

** Mid
:PROPERTIES:
:CUSTOM_ID: mid
:END:

*** Leaf
:PROPERTIES:
:CUSTOM_ID: leaf
:END:

**** Buried unique
:PROPERTIES:
:CUSTOM_ID: buried
:END:
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tree.org"), []byte(tree), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORG_DIR", dir)
	client := laraveltest.New(t, bootstrap.Options())
	client.Get("/").AssertOK().AssertSee("Leaf").AssertDontSee("Buried unique")
	client.Post("/nodes/leaf/toggle", url.Values{"depth": {"2"}, "q": {""}, "zoom": {""}}).
		AssertOK().
		AssertSee("Buried unique")
	client.Post("/nodes/top/toggle", url.Values{"depth": {"0"}, "q": {""}, "zoom": {""}}).
		AssertOK().
		AssertDontSee("Mid")
}

func TestRailwayGeneratedHostIsTrusted(t *testing.T) {
	t.Setenv("RAILWAY_PROJECT_ID", "proj")
	client := productionClient(t)
	page := httptest.NewRequest(http.MethodGet, "/", nil)
	page.Host = "lessorg-production.up.railway.app"
	client.Do(page).AssertOK().AssertSee("lessorg")
	other := httptest.NewRequest(http.MethodGet, "/", nil)
	other.Host = "evil.test"
	client.Do(other).AssertStatus(http.StatusBadRequest)
}

func TestRailwayHostIsRejectedOffRailway(t *testing.T) {
	client := productionClient(t)
	page := httptest.NewRequest(http.MethodGet, "/", nil)
	page.Host = "lessorg-production.up.railway.app"
	client.Do(page).AssertStatus(http.StatusBadRequest)
}

func productionClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	t.Setenv("ORG_DIR", t.TempDir())
	opts := bootstrap.Options()
	cfg := laraveltest.Config()
	cfg.App.Env = config.Production
	opts.Config = cfg
	return laraveltest.New(t, opts)
}
