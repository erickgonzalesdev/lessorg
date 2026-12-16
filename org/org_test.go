package org

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `Notes before the first heading stay in the file.

* TODO [#A] Alpha :nav:work:
:PROPERTIES:
:CUSTOM_ID: alpha
:END:

Intro line with *bold* and a <tag>.

** Beta

Child body.

* Gamma
`

func TestParseHeadingsTagsPropertiesAndBody(t *testing.T) {
	root := parse("notes.org", sample)
	if len(root.Children) != 2 {
		t.Fatalf("top headings: got %d", len(root.Children))
	}
	alpha := root.Children[0]
	if alpha.Todo != "TODO" || alpha.Priority != "A" || alpha.Title != "Alpha" {
		t.Fatalf("headline: %#v", alpha)
	}
	if strings.Join(alpha.Tags, ",") != "nav,work" {
		t.Fatalf("tags: %#v", alpha.Tags)
	}
	if alpha.Props["CUSTOM_ID"] != "alpha" {
		t.Fatalf("custom id: %#v", alpha.Props)
	}
	if alpha.Body != "Intro line with *bold* and a <tag>." {
		t.Fatalf("body: %q", alpha.Body)
	}
	if len(alpha.Children) != 1 || alpha.Children[0].Title != "Beta" {
		t.Fatalf("children: %#v", alpha.Children)
	}
	if alpha.Children[0].Body != "Child body." {
		t.Fatalf("child body: %q", alpha.Children[0].Body)
	}
	if strings.Contains(alpha.Source(), "** Beta") {
		t.Fatalf("source included a child:\n%s", alpha.Source())
	}
	if !strings.Contains(alpha.Subtree(), "** Beta") || strings.Contains(alpha.Subtree(), "* Gamma") {
		t.Fatalf("subtree:\n%s", alpha.Subtree())
	}
	if !strings.Contains(alpha.Source(), ":CUSTOM_ID: alpha") {
		t.Fatalf("source lost the drawer:\n%s", alpha.Source())
	}
	if root.Children[1].Title != "Gamma" || root.Children[1].Body != "" {
		t.Fatalf("gamma: %#v", root.Children[1])
	}
}

func TestIDsAndFilter(t *testing.T) {
	root := parse("notes.org", sample+"* Same\n\n* Same\n")
	tree := &Tree{Roots: root.Children}
	tree.index()
	alpha, ok := tree.Get("alpha")
	if !ok || alpha.Title != "Alpha" {
		t.Fatal("missing alpha")
	}
	beta, ok := tree.Get("alpha~beta")
	if !ok || beta.Title != "Beta" {
		t.Fatal("missing beta")
	}
	if _, ok := tree.Get("same"); !ok {
		t.Fatal("missing same")
	}
	if _, ok := tree.Get("same-2"); !ok {
		t.Fatal("missing same-2")
	}
	if !Keep(alpha, "child") {
		t.Fatal("parent should stay when a child matches")
	}
	if Keep(root.Children[1], "child") {
		t.Fatal("gamma should drop")
	}
	if !ForceOpen(alpha, "child") {
		t.Fatal("alpha should open toward the match")
	}
	anc := beta.Ancestors()
	if len(anc) != 1 || anc[0].ID != "alpha" {
		t.Fatalf("ancestors: %#v", anc)
	}
	counts := tree.TagCounts()
	if len(counts) != 2 || counts[0].Name != "nav" || counts[1].Name != "work" {
		t.Fatalf("tags: %#v", counts)
	}
}

func TestRenderEscapesAndMarkup(t *testing.T) {
	html := string(Render("Hello <script>alert(1)</script> and *bold* and /italic/.", nil))
	if strings.Contains(html, "<script>") {
		t.Fatalf("script was not escaped: %s", html)
	}
	if !strings.Contains(html, "<strong>bold</strong>") || !strings.Contains(html, "<em>italic</em>") {
		t.Fatalf("markup: %s", html)
	}
	html = string(Render("See [[https://example.com][Example]] and [[id:alpha][the map]].", func(id string) (string, bool) {
		return "Alpha", id == "alpha"
	}))
	if !strings.Contains(html, `href="https://example.com"`) || !strings.Contains(html, `href="/read/alpha"`) {
		t.Fatalf("links: %s", html)
	}
	html = string(Render("- one\n- <two>\n\n#+BEGIN_SRC\n<script>\n#+END_SRC\n", nil))
	if !strings.Contains(html, "<ul>") || !strings.Contains(html, "&lt;two&gt;") || !strings.Contains(html, "&lt;script&gt;") {
		t.Fatalf("list or code: %s", html)
	}
	if !strings.Contains(html, "<pre><code>") {
		t.Fatalf("code block: %s", html)
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.org"), []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := store.Tree()
	if err != nil {
		t.Fatal(err)
	}
	alpha, ok := tree.Get("alpha")
	if !ok {
		t.Fatal("alpha")
	}
	updated := "* DONE [#B] Alpha renamed :nav:\n:PROPERTIES:\n:CUSTOM_ID: alpha\n:END:\n\nRenamed body.\n\n** Beta\n\nChild body.\n"
	if err := store.Update("alpha", updated); err != nil {
		t.Fatal(err)
	}
	tree, err = store.Tree()
	if err != nil {
		t.Fatal(err)
	}
	alpha, ok = tree.Get("alpha")
	if !ok || alpha.Title != "Alpha renamed" || alpha.Todo != "DONE" || alpha.Body != "Renamed body." {
		t.Fatalf("updated: %#v body %q", alpha, alpha.Body)
	}
	beta, ok := tree.Get("alpha~beta")
	if !ok || beta.Body != "Child body." {
		t.Fatal("child was not preserved")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "notes.org"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Notes before the first heading") {
		t.Fatalf("preamble lost:\n%s", raw)
	}
	id, err := store.Create("alpha", "Child two", "Fresh.", []string{"nav", "nav", "!!!"})
	if err != nil {
		t.Fatal(err)
	}
	if id != "child-two" {
		t.Fatalf("id: %s", id)
	}
	tree, err = store.Tree()
	if err != nil {
		t.Fatal(err)
	}
	alpha, _ = tree.Get("alpha")
	if len(alpha.Children) != 2 || alpha.Children[1].Title != "Child two" {
		t.Fatalf("children: %#v", alpha.Children)
	}
	if _, ok := tree.Get("alpha~beta"); !ok {
		t.Fatal("beta id changed")
	}
	top, err := store.Create("", "Standalone", "Alone.", []string{"Reading"})
	if err != nil {
		t.Fatal(err)
	}
	if top != "standalone" {
		t.Fatalf("top id: %s", top)
	}
	if _, err := os.Stat(filepath.Join(dir, "standalone.org")); err != nil {
		t.Fatal(err)
	}
	if err := store.Update("missing", "* Missing\n"); err != ErrNotFound {
		t.Fatalf("missing: %v", err)
	}
	if err := store.Update("alpha", "** Wrong level\n"); err != ErrLevel {
		t.Fatalf("level: %v", err)
	}
	if err := store.Update("alpha", "* Alpha\n\n* Sibling\n"); err != ErrShallow {
		t.Fatalf("shallow: %v", err)
	}
}

func TestInsertOrgFragment(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.org"), []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.Insert("alpha", "* TODO [#B] Nested :nav:\n\nHello nested.\n\n** Deeper\n\nUnder.\n")
	if err != nil {
		t.Fatal(err)
	}
	if id != "nested" {
		t.Fatalf("id: %s", id)
	}
	tree, err := store.Tree()
	if err != nil {
		t.Fatal(err)
	}
	nested, ok := tree.Get("nested")
	if !ok || nested.Level != 2 || nested.Todo != "TODO" || nested.Priority != "B" || nested.Body != "Hello nested." {
		t.Fatalf("nested: %#v body %q", nested, nested.Body)
	}
	if len(nested.Tags) != 1 || nested.Tags[0] != "nav" {
		t.Fatalf("tags: %#v", nested.Tags)
	}
	if len(nested.Children) != 1 || nested.Children[0].Title != "Deeper" || nested.Children[0].Level != 3 || nested.Children[0].Body != "Under." {
		t.Fatalf("deeper: %#v", nested.Children)
	}
	alpha, _ := tree.Get("alpha")
	if len(alpha.Children) != 2 || alpha.Children[0].Title != "Beta" || alpha.Children[1].ID != "nested" {
		t.Fatalf("alpha children: %#v", alpha.Children)
	}
	if _, ok := tree.Get("gamma"); !ok {
		t.Fatal("gamma was overwritten")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "notes.org"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "** TODO [#B] Nested") || !strings.Contains(text, "Hello nested.\n\n*** Deeper") || !strings.Contains(text, "Notes before the first heading") {
		t.Fatalf("file:\n%s", text)
	}
	if _, err := store.Insert("alpha", "Just a paragraph.\n"); err != ErrOrg {
		t.Fatalf("prose: %v", err)
	}

	top, err := store.Insert("", "*** Kept id\n:PROPERTIES:\n:CUSTOM_ID: kept\n:END:\n\nAlone.\n\n**** Child\n")
	if err != nil {
		t.Fatal(err)
	}
	if top != "kept" {
		t.Fatalf("top id: %s", top)
	}
	tree, err = store.Tree()
	if err != nil {
		t.Fatal(err)
	}
	kept, ok := tree.Get("kept")
	if !ok || kept.Level != 1 || len(kept.Children) != 1 || kept.Children[0].Level != 2 {
		t.Fatalf("kept: %#v", kept)
	}
	if _, err := os.Stat(filepath.Join(dir, "kept-id.org")); err != nil {
		t.Fatal(err)
	}

	dropped := "* Alpha\n\nOnly this.\n"
	if err := store.Update("alpha", dropped); err != nil {
		t.Fatal(err)
	}
	tree, err = store.Tree()
	if err != nil {
		t.Fatal(err)
	}
	alpha, ok = tree.Get("alpha")
	if !ok || alpha.Body != "Only this." || len(alpha.Children) != 0 {
		t.Fatalf("children should be gone: %#v", alpha)
	}
	if _, ok := tree.Get("gamma"); !ok {
		t.Fatal("gamma went with the children")
	}
}

func TestLoadReadsNestedOrgFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes", "nested.org"), []byte("* Nested file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".hidden", "secret.org"), []byte("* Secret file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := store.Tree()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := tree.Get("nested-file"); !ok {
		t.Fatal("nested file was skipped")
	}
	if _, ok := tree.Get("secret-file"); ok {
		t.Fatal("hidden directory was read")
	}
	if _, ok := tree.Get("notes"); ok {
		t.Fatal("directory became a heading")
	}
}

func TestPlainExcerpt(t *testing.T) {
	got := PlainExcerpt("# comment\n\nA short line about serif type.\n\nNext.", 80)
	if got != "A short line about serif type." {
		t.Fatalf("excerpt: %q", got)
	}
}
