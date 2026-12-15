package org

import (
	"html"
	"html/template"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Render turns a heading body into HTML. It escapes text and only emits tags
// for the org subset this wiki understands.
func Render(body string, titleOf func(string) (string, bool)) template.HTML {
	if titleOf == nil {
		titleOf = func(string) (string, bool) { return "", false }
	}
	body = strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(body, "\n")
	var blocks []string
	for i := 0; i < len(lines); {
		trim := strings.TrimSpace(lines[i])
		if trim == "" || strings.HasPrefix(trim, "# ") || trim == "#" {
			i++
			continue
		}
		upper := strings.ToUpper(trim)
		if strings.HasPrefix(upper, "#+BEGIN_SRC") {
			i++
			var code []string
			for i < len(lines) && !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(lines[i])), "#+END_SRC") {
				code = append(code, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			blocks = append(blocks, "<pre><code>"+html.EscapeString(strings.Join(code, "\n"))+"</code></pre>")
			continue
		}
		if strings.HasPrefix(upper, "#+BEGIN_QUOTE") {
			i++
			var quote []string
			for i < len(lines) && !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(lines[i])), "#+END_QUOTE") {
				quote = append(quote, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			inner := strings.Trim(strings.Join(quote, "\n"), "\n")
			blocks = append(blocks, "<blockquote><p>"+string(inline(flatten(inner), titleOf))+"</p></blockquote>")
			continue
		}
		if isListItem(lines[i]) {
			ordered := isOrderedItem(lines[i])
			var items []string
			for i < len(lines) && isListItem(lines[i]) && isOrderedItem(lines[i]) == ordered {
				items = append(items, listText(lines[i]))
				i++
			}
			tag := "ul"
			if ordered {
				tag = "ol"
			}
			var b strings.Builder
			b.WriteString("<" + tag + ">")
			for _, item := range items {
				b.WriteString("<li>" + string(inline(item, titleOf)) + "</li>")
			}
			b.WriteString("</" + tag + ">")
			blocks = append(blocks, b.String())
			continue
		}
		var para []string
		for i < len(lines) {
			trim = strings.TrimSpace(lines[i])
			if trim == "" || isListItem(lines[i]) || isBlockStart(trim) {
				break
			}
			if strings.HasPrefix(trim, "# ") || trim == "#" {
				i++
				continue
			}
			para = append(para, trim)
			i++
		}
		if len(para) > 0 {
			blocks = append(blocks, "<p>"+string(inline(strings.Join(para, " "), titleOf))+"</p>")
		}
	}
	return template.HTML(strings.Join(blocks, "\n"))
}

// PlainExcerpt is the first paragraph of body, shortened for the outline header.
func PlainExcerpt(body string, limit int) string {
	if limit <= 0 {
		return ""
	}
	var b strings.Builder
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			if b.Len() > 0 {
				break
			}
			continue
		}
		if strings.HasPrefix(t, "#+") || strings.HasPrefix(t, "# ") || strings.HasPrefix(strings.ToUpper(t), ":PROPERTIES:") || t == ":END:" || strings.HasPrefix(t, ":") && strings.Contains(t[1:], ":") {
			continue
		}
		if isListItem(line) {
			t = listText(line)
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(t)
	}
	s := strings.TrimSpace(b.String())
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	s = string(runes[:limit])
	if i := strings.LastIndex(s, " "); i > 40 {
		s = s[:i]
	}
	return strings.TrimRight(s, " ,;:") + "…"
}

func flatten(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func isBlockStart(trim string) bool {
	upper := strings.ToUpper(trim)
	return strings.HasPrefix(upper, "#+BEGIN_SRC") || strings.HasPrefix(upper, "#+BEGIN_QUOTE")
}

func isListItem(line string) bool {
	t := strings.TrimLeft(line, " \t")
	if t == "" {
		return false
	}
	if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "+ ") {
		return true
	}
	i := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	if i == 0 || i >= len(t) {
		return false
	}
	if t[i] != '.' && t[i] != ')' {
		return false
	}
	return i+1 < len(t) && t[i+1] == ' '
}

func isOrderedItem(line string) bool {
	t := strings.TrimLeft(line, " \t")
	return t != "" && t[0] >= '0' && t[0] <= '9'
}

func listText(line string) string {
	t := strings.TrimLeft(line, " \t")
	if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "+ ") {
		return strings.TrimSpace(t[2:])
	}
	i := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	if i < len(t) && (t[i] == '.' || t[i] == ')') {
		return strings.TrimSpace(t[i+1:])
	}
	return strings.TrimSpace(t)
}

func inline(s string, titleOf func(string) (string, bool)) template.HTML {
	var b strings.Builder
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "[[") {
			if link, next, ok := parseLink(s, i, titleOf); ok {
				b.WriteString(link)
				i = next
				continue
			}
		}
		if i < len(s) {
			if marker, ok := markupMarker(s[i]); ok {
				if inner, next, ok := parseMarkup(s, i, marker); ok {
					esc := html.EscapeString(inner)
					switch marker {
					case '*':
						b.WriteString("<strong>" + esc + "</strong>")
					case '/':
						b.WriteString("<em>" + esc + "</em>")
					case '_':
						b.WriteString(`<span class="underline">` + esc + "</span>")
					default:
						b.WriteString("<code>" + esc + "</code>")
					}
					i = next
					continue
				}
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteString(html.EscapeString(string(r)))
		i += size
	}
	return template.HTML(b.String())
}

func markupMarker(c byte) (byte, bool) {
	switch c {
	case '*', '/', '=', '~', '_':
		return c, true
	default:
		return 0, false
	}
}

func parseMarkup(s string, i int, marker byte) (string, int, bool) {
	if i >= len(s) || s[i] != marker {
		return "", 0, false
	}
	if i > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:i])
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return "", 0, false
		}
	}
	j := i + 1
	if j >= len(s) || s[j] == ' ' || s[j] == marker {
		return "", 0, false
	}
	for k := j; k < len(s); k++ {
		if s[k] == '\n' {
			return "", 0, false
		}
		if s[k] != marker {
			continue
		}
		if k == j || s[k-1] == ' ' {
			return "", 0, false
		}
		if k+1 < len(s) {
			r, _ := utf8.DecodeRuneInString(s[k+1:])
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				return "", 0, false
			}
		}
		return s[j:k], k + 1, true
	}
	return "", 0, false
}

func parseLink(s string, i int, titleOf func(string) (string, bool)) (string, int, bool) {
	rest := s[i+2:]
	end := strings.Index(rest, "]]")
	if end < 0 {
		return "", 0, false
	}
	inside := rest[:end]
	next := i + 2 + end + 2
	target := inside
	desc := ""
	if cut, description, ok := strings.Cut(inside, "]["); ok {
		target = cut
		desc = description
	}
	target = strings.TrimSpace(target)
	if strings.ContainsAny(target, "\"' <>") {
		return "", 0, false
	}
	bare := desc == ""
	if bare {
		desc = target
	}
	href := ""
	switch {
	case strings.HasPrefix(target, "https://"), strings.HasPrefix(target, "http://"), strings.HasPrefix(target, "mailto:"):
		href = target
	case strings.HasPrefix(target, "id:"):
		id := strings.TrimPrefix(target, "id:")
		if id == "" || strings.Contains(id, "/") {
			return "", 0, false
		}
		href = "/read/" + id
		if bare {
			if title, ok := titleOf(id); ok && title != "" {
				desc = title
			}
		}
	default:
		return "", 0, false
	}
	return `<a href="` + html.EscapeString(href) + `">` + html.EscapeString(desc) + `</a>`, next, true
}
