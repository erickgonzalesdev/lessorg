package outline

import (
	"net/url"
	"sort"
	"strconv"
	"strings"

	"app/org"
	"app/page"
)

func parseSet(raw string) map[string]bool {
	set := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" && !strings.Contains(part, ",") {
			set[part] = true
		}
	}
	return set
}

func formatSet(set map[string]bool) string {
	if len(set) == 0 {
		return ""
	}
	ids := make([]string, 0, len(set))
	for id, on := range set {
		if on && id != "" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return strings.Join(ids, ",")
}

// openThrough is the deepest row that starts open: a heading and the row under it.
const openThrough = 1

func depthOf(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func isExpanded(n *org.Node, depth int, open, closed map[string]bool, q string) bool {
	if n == nil || len(n.Children) == 0 {
		return false
	}
	if strings.TrimSpace(q) != "" {
		return org.ForceOpen(n, q)
	}
	if closed[n.ID] {
		return false
	}
	if open[n.ID] {
		return true
	}
	return depth <= openThrough
}

func applyToggle(n *org.Node, depth int, q string, open, closed map[string]bool) {
	if isExpanded(n, depth, open, closed, q) {
		delete(open, n.ID)
		closed[n.ID] = true
		return
	}
	delete(closed, n.ID)
	if depth > openThrough {
		open[n.ID] = true
	}
}

func outlineURL(zoom, q string) string {
	path := "/"
	if zoom != "" {
		path = "/z/" + url.PathEscape(zoom)
	}
	if strings.TrimSpace(q) == "" {
		return path
	}
	return path + "?q=" + url.QueryEscape(q)
}

func tagLinks(tags []string) []page.TagLink {
	out := make([]page.TagLink, 0, len(tags))
	for _, tag := range tags {
		out = append(out, page.TagLink{Name: tag, URL: "/tags/" + url.PathEscape(tag)})
	}
	return out
}

func domID(id string) string {
	var b strings.Builder
	b.WriteString("n-")
	for _, r := range id {
		switch r {
		case '_':
			b.WriteString("_u_")
		case '~':
			b.WriteString("_t_")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func buildNodes(nodes []*org.Node, depth int, open, closed map[string]bool, q, zoom string) []page.NodeView {
	var out []page.NodeView
	for _, n := range nodes {
		if view, ok := buildNode(n, depth, open, closed, q, zoom); ok {
			out = append(out, view)
		}
	}
	return out
}

func buildNode(n *org.Node, depth int, open, closed map[string]bool, q, zoom string) (page.NodeView, bool) {
	if strings.TrimSpace(q) != "" && !org.Keep(n, q) {
		return page.NodeView{}, false
	}
	expanded := isExpanded(n, depth, open, closed, q)
	view := page.NodeView{
		DOMID:       domID(n.ID),
		ID:          n.ID,
		Title:       n.Title,
		Todo:        n.Todo,
		Priority:    n.Priority,
		Tags:        tagLinks(n.Tags),
		HasChildren: len(n.Children) > 0,
		Expanded:    expanded,
		Depth:       depth,
		Query:       q,
		Zoom:        zoom,
		ToggleURL:   "/nodes/" + url.PathEscape(n.ID) + "/toggle",
		ZoomURL:     "/z/" + url.PathEscape(n.ID),
		WriteURL:    "/new?parent=" + url.QueryEscape(n.ID),
		Count:       len(n.Children),
	}
	if expanded {
		view.Children = buildNodes(n.Children, depth+1, open, closed, q, zoom)
	}
	return view, true
}

func placeTree(roots []*org.Node, here map[string]bool, q string) page.PlaceNode {
	if here == nil {
		here = map[string]bool{}
	}
	q = strings.TrimSpace(q)
	onPath := map[string]bool{}
	var mark func(*org.Node) bool
	mark = func(n *org.Node) bool {
		if n == nil {
			return false
		}
		hit := here[n.ID]
		for _, child := range n.Children {
			if mark(child) {
				hit = true
			}
		}
		if hit {
			onPath[n.ID] = true
		}
		return hit
	}
	for _, root := range roots {
		mark(root)
	}
	var walk func([]*org.Node) []page.PlaceNode
	walk = func(nodes []*org.Node) []page.PlaceNode {
		var out []page.PlaceNode
		for _, n := range nodes {
			if q != "" && !onPath[n.ID] && !org.Keep(n, q) {
				continue
			}
			item := page.PlaceNode{
				ID:   n.ID,
				Name: n.Title,
				URL:  "/z/" + url.PathEscape(n.ID),
				Here: here[n.ID],
			}
			if onPath[n.ID] {
				item.Children = walk(n.Children)
			}
			out = append(out, item)
		}
		return out
	}
	return page.PlaceNode{
		Name:     "Outline",
		URL:      "/",
		Here:     len(here) == 0,
		Children: walk(roots),
	}
}
