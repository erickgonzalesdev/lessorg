package org

import (
	"fmt"
	"strings"
	"unicode"
)

// TagCount is how many headings carry a tag.
type TagCount struct {
	Name  string
	Count int
}

// Tree is the forest of every org file, indexed by heading id.
type Tree struct {
	Roots []*Node
	byID  map[string]*Node
}

// Get returns the heading with that id.
func (t *Tree) Get(id string) (*Node, bool) {
	if t == nil {
		return nil, false
	}
	n, ok := t.byID[id]
	return n, ok
}

// Title resolves an id link to the heading title.
func (t *Tree) Title(id string) (string, bool) {
	n, ok := t.Get(id)
	if !ok {
		return "", false
	}
	return n.Title, true
}

func (t *Tree) index() {
	t.byID = map[string]*Node{}
	for _, root := range t.Roots {
		t.walk(root, "")
	}
}

func (t *Tree) walk(n *Node, parentID string) {
	if n.Level > 0 {
		base := ""
		if id := n.Props["CUSTOM_ID"]; validCustomID(id) {
			base = id
		} else if parentID == "" {
			base = slug(n.Title)
		} else {
			base = parentID + "~" + slug(n.Title)
		}
		id := base
		if _, exists := t.byID[id]; exists {
			for i := 2; ; i++ {
				cand := fmt.Sprintf("%s-%d", base, i)
				if _, ok := t.byID[cand]; !ok {
					id = cand
					break
				}
			}
		}
		n.ID = id
		t.byID[id] = n
		parentID = id
	}
	for _, child := range n.Children {
		t.walk(child, parentID)
	}
}

func validCustomID(id string) bool {
	if id == "" || strings.Contains(id, "/") {
		return false
	}
	for _, r := range id {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_' || r == '~' {
			continue
		}
		return false
	}
	return true
}

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	dash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "node"
	}
	return out
}

// Keep reports whether a heading, or one of its descendants, matches q.
// An empty query keeps everything.
func Keep(n *Node, q string) bool {
	q = strings.TrimSpace(q)
	if q == "" {
		return true
	}
	if matches(n, q) {
		return true
	}
	for _, child := range n.Children {
		if Keep(child, q) {
			return true
		}
	}
	return false
}

// ForceOpen reports whether a filtered tree should show this heading's children.
func ForceOpen(n *Node, q string) bool {
	q = strings.TrimSpace(q)
	if q == "" {
		return false
	}
	for _, child := range n.Children {
		if Keep(child, q) {
			return true
		}
	}
	return false
}

func matches(n *Node, q string) bool {
	q = strings.ToLower(q)
	if strings.Contains(strings.ToLower(n.Title), q) ||
		strings.Contains(strings.ToLower(n.Body), q) ||
		strings.Contains(strings.ToLower(n.Todo), q) ||
		strings.Contains(strings.ToLower(n.Priority), q) {
		return true
	}
	for _, tag := range n.Tags {
		if strings.Contains(strings.ToLower(tag), q) {
			return true
		}
	}
	return false
}

// TagCounts lists every tag in the forest, by name.
func (t *Tree) TagCounts() []TagCount {
	counts := map[string]int{}
	var walk func(*Node)
	walk = func(n *Node) {
		seen := map[string]bool{}
		for _, tag := range n.Tags {
			if seen[tag] {
				continue
			}
			seen[tag] = true
			counts[tag]++
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	for _, root := range t.Roots {
		walk(root)
	}
	out := make([]TagCount, 0, len(counts))
	for name, count := range counts {
		out = append(out, TagCount{Name: name, Count: count})
	}
	sortTags(out)
	return out
}

func sortTags(tags []TagCount) {
	for i := 1; i < len(tags); i++ {
		j := i
		for j > 0 && tags[j].Name < tags[j-1].Name {
			tags[j], tags[j-1] = tags[j-1], tags[j]
			j--
		}
	}
}

// Tagged returns every heading that carries tag, in outline order.
func (t *Tree) Tagged(tag string) []*Node {
	var out []*Node
	var walk func(*Node)
	walk = func(n *Node) {
		for _, item := range n.Tags {
			if item == tag {
				out = append(out, n)
				break
			}
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	for _, root := range t.Roots {
		walk(root)
	}
	return out
}

func uniqueID(t *Tree, base string) string {
	if base == "" {
		base = "node"
	}
	if _, ok := t.byID[base]; !ok {
		return base
	}
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d", base, i)
		if _, ok := t.byID[cand]; !ok {
			return cand
		}
	}
}
