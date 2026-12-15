package org

import (
	"path/filepath"
	"strings"
	"unicode"
)

// Keywords recognized at the start of a headline. Anything else stays in the title.
var keywords = map[string]bool{
	"TODO":      true,
	"DONE":      true,
	"NEXT":      true,
	"WAITING":   true,
	"CANCELLED": true,
}

// Node is one heading. Level 0 is a file container and is not shown.
type Node struct {
	ID         string
	Level      int
	Todo       string
	Priority   string
	Title      string
	Tags       []string
	Props      map[string]string
	Body       string
	HeadStart  int
	BodyEnd    int
	SubtreeEnd int
	Children   []*Node
	Parent     *Node
	file       *sourceFile
}

type sourceFile struct {
	path   string
	source string
}

// FileName is the org file this heading lives in.
func (n *Node) FileName() string {
	if n == nil || n.file == nil {
		return ""
	}
	return filepath.Base(n.file.path)
}

// Source is the headline and its own text, without child headings.
func (n *Node) Source() string {
	if n == nil || n.file == nil {
		return ""
	}
	if n.HeadStart < 0 || n.BodyEnd > len(n.file.source) || n.HeadStart > n.BodyEnd {
		return ""
	}
	return strings.TrimRight(n.file.source[n.HeadStart:n.BodyEnd], "\n")
}

// Subtree is the headline and every heading under it.
func (n *Node) Subtree() string {
	if n == nil || n.file == nil {
		return ""
	}
	if n.HeadStart < 0 || n.SubtreeEnd > len(n.file.source) || n.HeadStart > n.SubtreeEnd {
		return ""
	}
	return strings.TrimRight(n.file.source[n.HeadStart:n.SubtreeEnd], "\n")
}

// Ancestors returns parent headings from the root down, excluding this node.
func (n *Node) Ancestors() []*Node {
	var chain []*Node
	for p := n.Parent; p != nil && p.Level > 0; p = p.Parent {
		chain = append(chain, p)
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain
}

type lineSpan struct {
	start int
	text  string
}

func parse(path, source string) *Node {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	file := &sourceFile{path: path, source: source}
	root := &Node{Level: 0, Props: map[string]string{}, file: file, HeadStart: 0}
	stack := []*Node{root}
	for _, line := range splitLines(source) {
		level, rest, ok := headingLevel(line.text)
		if !ok {
			continue
		}
		todo, priority, title, tags := parseHeadline(rest)
		node := &Node{
			Level:     level,
			Todo:      todo,
			Priority:  priority,
			Title:     title,
			Tags:      tags,
			Props:     map[string]string{},
			HeadStart: line.start,
			file:      file,
		}
		for len(stack) > 1 && stack[len(stack)-1].Level >= level {
			stack = stack[:len(stack)-1]
		}
		parent := stack[len(stack)-1]
		parent.Children = append(parent.Children, node)
		node.Parent = parent
		stack = append(stack, node)
	}
	if len(root.Children) == 0 && strings.TrimSpace(source) != "" {
		title := strings.TrimSuffix(filepath.Base(path), ".org")
		node := &Node{
			Level:      1,
			Title:      title,
			Props:      map[string]string{},
			Body:       strings.TrimSpace(source),
			HeadStart:  0,
			BodyEnd:    len(source),
			SubtreeEnd: len(source),
			file:       file,
			Parent:     root,
		}
		root.Children = []*Node{node}
		return root
	}
	finish(root, source, len(source))
	return root
}

func finish(n *Node, source string, limit int) {
	n.SubtreeEnd = limit
	if len(n.Children) == 0 {
		n.BodyEnd = limit
	} else {
		n.BodyEnd = n.Children[0].HeadStart
		for i, child := range n.Children {
			end := limit
			if i+1 < len(n.Children) {
				end = n.Children[i+1].HeadStart
			}
			finish(child, source, end)
		}
	}
	if n.Level == 0 {
		return
	}
	raw := source[n.HeadStart:n.BodyEnd]
	nl := strings.IndexByte(raw, '\n')
	body := ""
	if nl >= 0 {
		body = raw[nl+1:]
	}
	n.Props, n.Body = splitProps(body)
	if n.Props == nil {
		n.Props = map[string]string{}
	}
}

func splitLines(source string) []lineSpan {
	var out []lineSpan
	i := 0
	for i < len(source) {
		j := strings.IndexByte(source[i:], '\n')
		if j < 0 {
			out = append(out, lineSpan{start: i, text: source[i:]})
			break
		}
		out = append(out, lineSpan{start: i, text: source[i : i+j]})
		i += j + 1
	}
	return out
}

func headingLevel(line string) (int, string, bool) {
	i := 0
	for i < len(line) && line[i] == '*' {
		i++
	}
	if i == 0 || i >= len(line) || (line[i] != ' ' && line[i] != '\t') {
		return 0, "", false
	}
	return i, strings.TrimSpace(line[i:]), true
}

func parseHeadline(rest string) (todo, priority, title string, tags []string) {
	rest = strings.TrimSpace(rest)
	if word, after, ok := cutWord(rest); ok && keywords[word] {
		todo = word
		rest = strings.TrimSpace(after)
	}
	if strings.HasPrefix(rest, "[#") && len(rest) >= 4 && rest[3] == ']' && rest[2] != ' ' {
		priority = strings.ToUpper(string(rest[2]))
		rest = strings.TrimSpace(rest[4:])
	}
	title = rest
	if strings.HasSuffix(rest, ":") {
		sp := strings.LastIndex(rest, " ")
		last := rest
		if sp >= 0 {
			last = rest[sp+1:]
		}
		if parsed, ok := tagToken(last); ok {
			tags = parsed
			if sp >= 0 {
				title = strings.TrimSpace(rest[:sp])
			} else {
				title = ""
			}
		}
	}
	return todo, priority, title, tags
}

func cutWord(s string) (string, string, bool) {
	s = strings.TrimLeftFunc(s, unicode.IsSpace)
	if s == "" {
		return "", "", false
	}
	i := 0
	for i < len(s) && !unicode.IsSpace(rune(s[i])) {
		i++
	}
	return s[:i], s[i:], true
}

func tagToken(s string) ([]string, bool) {
	if len(s) < 3 || !strings.HasPrefix(s, ":") || !strings.HasSuffix(s, ":") {
		return nil, false
	}
	parts := strings.Split(s[1:len(s)-1], ":")
	if len(parts) == 0 {
		return nil, false
	}
	for _, part := range parts {
		if part == "" || !tagChars(part) {
			return nil, false
		}
	}
	return parts, true
}

func tagChars(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func splitProps(body string) (map[string]string, string) {
	raw := strings.Split(body, "\n")
	i := 0
	for i < len(raw) && strings.TrimSpace(raw[i]) == "" {
		i++
	}
	if i >= len(raw) || strings.TrimSpace(raw[i]) != ":PROPERTIES:" {
		return map[string]string{}, strings.Trim(body, "\n")
	}
	props := map[string]string{}
	j := i + 1
	for j < len(raw) && strings.TrimSpace(raw[j]) != ":END:" {
		line := strings.TrimSpace(raw[j])
		if strings.HasPrefix(line, ":") {
			rest := strings.TrimPrefix(line, ":")
			key, val, ok := strings.Cut(rest, ":")
			if ok {
				props[strings.TrimSpace(key)] = strings.TrimSpace(val)
			}
		}
		j++
	}
	if j >= len(raw) || strings.TrimSpace(raw[j]) != ":END:" {
		return map[string]string{}, strings.Trim(body, "\n")
	}
	rest := strings.Join(raw[j+1:], "\n")
	return props, strings.Trim(rest, "\n")
}

func headingIn(body string) bool {
	for _, line := range strings.Split(body, "\n") {
		if _, _, ok := headingLevel(line); ok {
			return true
		}
	}
	return false
}
