package org

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Error is a message safe to show on the page.
type Error string

func (e Error) Error() string { return string(e) }

const (
	ErrNotFound      Error = "That heading is not in the outline."
	ErrLevel         Error = "Keep the same number of stars on the first line."
	ErrShallow       Error = "A heading in this text is at the same level or above. Write it from the parent."
	ErrTitle         Error = "A title is required."
	ErrHeadingInBody Error = "The text contains a heading. Add that as its own heading instead."
	ErrOrg           Error = "Start with a heading, like * Title."
	ErrTooLong       Error = "That heading is too long."
)

// Store reads and writes org files in one directory.
type Store struct {
	dir string
	mu  sync.Mutex
}

// Open ensures dir exists and returns a store rooted there.
func Open(dir string) (*Store, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: abs}, nil
}

// Tree parses every org file in the directory.
func (s *Store) Tree() (*Tree, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

// Update replaces a heading and everything under it.
// The first line keeps its star count. Later headings have to sit below it.
func (s *Store) Update(id, raw string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tree, err := s.load()
	if err != nil {
		return err
	}
	node, ok := tree.Get(id)
	if !ok {
		return ErrNotFound
	}
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.TrimRight(raw, "\n") + "\n"
	if len(raw) > 200_000 {
		return ErrTooLong
	}
	if err := checkEdit(raw, node.Level); err != nil {
		return err
	}
	if node.file == nil {
		return ErrNotFound
	}
	src := node.file.source
	next := src[:node.HeadStart] + raw + src[node.SubtreeEnd:]
	return writeAtomic(node.file.path, next)
}

// Insert writes an org fragment under parentID, or into a new file when parentID is empty.
// The shallowest heading becomes a child of the parent (or a top-level heading).
// Deeper headings keep their relative depth. It returns the first new heading's id.
func (s *Store) Insert(parentID, raw string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.TrimSpace(raw)
	if raw == "" || !startsWithHeading(raw) {
		return "", ErrOrg
	}
	raw += "\n"
	if len(raw) > 200_000 {
		return "", ErrTooLong
	}
	frag := parse("fragment.org", raw)
	if len(frag.Children) == 0 {
		return "", ErrOrg
	}
	if frag.Children[0].HeadStart > 0 && strings.TrimSpace(raw[:frag.Children[0].HeadStart]) != "" {
		return "", ErrOrg
	}
	tree, err := s.load()
	if err != nil {
		return "", err
	}
	target := 1
	var parent *Node
	if parentID != "" {
		var ok bool
		parent, ok = tree.Get(parentID)
		if !ok || parent.file == nil {
			return "", ErrNotFound
		}
		target = parent.Level + 1
	}
	shift := target - shallowest(frag.Children)
	text, first := shiftFragment(frag.Children, shift, tree)
	if first == "" {
		return "", ErrOrg
	}
	if parent == nil {
		name := uniqueFile(s.dir, slug(frag.Children[0].Title))
		if err := writeAtomic(filepath.Join(s.dir, name), text); err != nil {
			return "", err
		}
		return first, nil
	}
	src := parent.file.source
	at := parent.SubtreeEnd
	if at > 0 && !strings.HasSuffix(src[:at], "\n") {
		text = "\n" + text
	}
	if err := writeAtomic(parent.file.path, src[:at]+text+src[at:]); err != nil {
		return "", err
	}
	return first, nil
}

// Create adds a heading under parentID, or a new file when parentID is empty.
// It returns the new heading's id.
func (s *Store) Create(parentID, title, body string, tags []string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	title = strings.TrimSpace(title)
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return "", ErrTitle
	}
	if len([]rune(title)) > 200 {
		return "", ErrTooLong
	}
	body = strings.ReplaceAll(strings.TrimSpace(body), "\r\n", "\n")
	if len(body) > 100_000 {
		return "", ErrTooLong
	}
	if headingIn(body) {
		return "", ErrHeadingInBody
	}
	tree, err := s.load()
	if err != nil {
		return "", err
	}
	tags = cleanTags(tags)
	id := uniqueID(tree, slug(title))
	if parentID == "" {
		content := FormatSection(1, title, tags, id, body)
		name := uniqueFile(s.dir, slug(title))
		if err := writeAtomic(filepath.Join(s.dir, name), content); err != nil {
			return "", err
		}
		return id, nil
	}
	parent, ok := tree.Get(parentID)
	if !ok || parent.file == nil {
		return "", ErrNotFound
	}
	section := FormatSection(parent.Level+1, title, tags, id, body)
	if !strings.HasSuffix(section, "\n") {
		section += "\n"
	}
	src := parent.file.source
	at := parent.SubtreeEnd
	if at > 0 && !strings.HasSuffix(src[:at], "\n") {
		section = "\n" + section
	}
	next := src[:at] + section + src[at:]
	if err := writeAtomic(parent.file.path, next); err != nil {
		return "", err
	}
	return id, nil
}

// FormatSection builds one heading, including its CUSTOM_ID drawer.
func FormatSection(level int, title string, tags []string, id, body string) string {
	if level < 1 {
		level = 1
	}
	var b strings.Builder
	for i := 0; i < level; i++ {
		b.WriteByte('*')
	}
	b.WriteByte(' ')
	b.WriteString(strings.TrimSpace(title))
	tags = cleanTags(tags)
	if len(tags) > 0 {
		b.WriteByte(' ')
		b.WriteByte(':')
		b.WriteString(strings.Join(tags, ":"))
		b.WriteByte(':')
	}
	b.WriteByte('\n')
	if id != "" {
		b.WriteString(":PROPERTIES:\n:CUSTOM_ID: ")
		b.WriteString(id)
		b.WriteString("\n:END:\n")
	}
	if strings.TrimSpace(body) != "" {
		b.WriteByte('\n')
		b.WriteString(strings.TrimSpace(body))
		b.WriteByte('\n')
	}
	return b.String()
}

// ParseTags splits a field of space-separated tag names.
func ParseTags(raw string) []string {
	return cleanTags(strings.Fields(raw))
}

func cleanTags(tags []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, tag := range tags {
		raw := strings.Trim(strings.TrimSpace(tag), ":")
		cleaned := slug(raw)
		if cleaned == "node" && !strings.EqualFold(raw, "node") {
			continue
		}
		if !tagChars(cleaned) || seen[cleaned] {
			continue
		}
		seen[cleaned] = true
		out = append(out, cleaned)
	}
	return out
}

func (s *Store) load() (*Tree, error) {
	names, err := orgFiles(s.dir)
	if err != nil {
		return nil, err
	}
	sortNames(names)
	var roots []*Node
	for _, name := range names {
		path := filepath.Join(s.dir, name)
		if !within(s.dir, path) {
			continue
		}
		buf, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		file := parse(path, string(buf))
		roots = append(roots, file.Children...)
	}
	tree := &Tree{Roots: roots}
	tree.index()
	return tree, nil
}

// orgFiles returns every .org file under dir, including subdirectories.
// A directory is not a heading. Hidden files and hidden directories are skipped.
func orgFiles(dir string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != dir && (strings.HasPrefix(name, ".") || !within(dir, path)) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".org") || !within(dir, path) {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		names = append(names, rel)
		return nil
	})
	return names, err
}

func sortNames(names []string) {
	for i := 1; i < len(names); i++ {
		j := i
		for j > 0 && names[j] < names[j-1] {
			names[j], names[j-1] = names[j-1], names[j]
			j--
		}
	}
}

func uniqueFile(dir, base string) string {
	if base == "" {
		base = "node"
	}
	name := base + ".org"
	if _, err := os.Stat(filepath.Join(dir, name)); errors.Is(err, os.ErrNotExist) {
		return name
	}
	for i := 2; ; i++ {
		name = fmt.Sprintf("%s-%d.org", base, i)
		if _, err := os.Stat(filepath.Join(dir, name)); errors.Is(err, os.ErrNotExist) {
			return name
		}
	}
}

func startsWithHeading(raw string) bool {
	for _, line := range strings.Split(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		_, _, ok := headingLevel(line)
		return ok
	}
	return false
}

func checkEdit(raw string, level int) error {
	lines := strings.Split(raw, "\n")
	got, _, ok := headingLevel(lines[0])
	if !ok || got != level {
		return ErrLevel
	}
	for _, line := range lines[1:] {
		child, _, isHeading := headingLevel(line)
		if isHeading && child <= level {
			return ErrShallow
		}
	}
	return nil
}

func shallowest(nodes []*Node) int {
	m := 0
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil || n.Level <= 0 {
			return
		}
		if m == 0 || n.Level < m {
			m = n.Level
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return m
}

func shiftFragment(nodes []*Node, shift int, tree *Tree) (string, string) {
	taken := map[string]bool{}
	var b strings.Builder
	var first string
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil || n.Level <= 0 {
			return
		}
		level := n.Level + shift
		if level < 1 {
			level = 1
		}
		id := assignID(tree, taken, n.Props["CUSTOM_ID"], n.Title)
		taken[id] = true
		if first == "" {
			first = id
		}
		writeHeading(&b, level, n, id)
		for _, child := range n.Children {
			b.WriteByte('\n')
			walk(child)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return b.String(), first
}

func assignID(tree *Tree, taken map[string]bool, want, title string) string {
	if validCustomID(want) && tree.byID[want] == nil && !taken[want] {
		return want
	}
	base := slug(title)
	id := base
	for i := 2; ; i++ {
		if tree.byID[id] == nil && !taken[id] && validCustomID(id) {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
}

func writeHeading(b *strings.Builder, level int, n *Node, id string) {
	for i := 0; i < level; i++ {
		b.WriteByte('*')
	}
	b.WriteByte(' ')
	if n.Todo != "" {
		b.WriteString(n.Todo)
		b.WriteByte(' ')
	}
	if n.Priority != "" {
		b.WriteString("[#")
		b.WriteString(n.Priority)
		b.WriteString("] ")
	}
	b.WriteString(strings.TrimSpace(n.Title))
	if len(n.Tags) > 0 {
		b.WriteString(" :")
		b.WriteString(strings.Join(n.Tags, ":"))
		b.WriteByte(':')
	}
	b.WriteByte('\n')
	if id != "" {
		b.WriteString(":PROPERTIES:\n:CUSTOM_ID: ")
		b.WriteString(id)
		b.WriteString("\n:END:\n")
	}
	if strings.TrimSpace(n.Body) != "" {
		b.WriteByte('\n')
		b.WriteString(strings.TrimSpace(n.Body))
		b.WriteByte('\n')
	}
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func writeAtomic(path, data string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".org-write-")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, werr := tmp.WriteString(data)
	cerr := tmp.Close()
	if werr != nil {
		os.Remove(tmpName)
		return werr
	}
	if cerr != nil {
		os.Remove(tmpName)
		return cerr
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}
