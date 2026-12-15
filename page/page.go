package page

import (
	"html/template"
	"net/http"

	"go.laravel.com/web"
)

// Page is the data every view receives.
type Page struct {
	Title       string
	Nav         string
	Path        string
	Theme       string
	Query       string
	Action      string
	Crumbs      []Crumb
	Heading     string
	Excerpt     string
	ReadURL     string
	EditURL     string
	NewURL      string
	ShowHead    bool
	FileName    string
	Todo        string
	Priority    string
	Tags        []TagLink
	Nodes       []NodeView
	Body        template.HTML
	Children    []Crumb
	Error       string
	Source      string
	ParentID    string
	ParentTitle string
	Tag         string
	TagList     []TagCount
	Paths       []PathView
	Empty       string
	Place       PlaceNode
}

// PlaceNode is one heading in the "where you are" tree.
// The open branch is the path. Siblings are the other places you can go.
type PlaceNode struct {
	ID       string
	Name     string
	URL      string
	Here     bool
	Children []PlaceNode
}

// Crumb is one step in a path. An empty URL is the current step.
type Crumb struct {
	Name string
	URL  string
}

// TagLink is a tag and the index it opens.
type TagLink struct {
	Name string
	URL  string
}

// TagCount is a tag and how many headings carry it.
type TagCount struct {
	Name  string
	Count int
}

// PathView is one heading shown with the path above it.
type PathView struct {
	Links []Crumb
}

// NodeView is one row of the outline, including the children currently shown.
type NodeView struct {
	DOMID       string
	ID          string
	Title       string
	Todo        string
	Priority    string
	Tags        []TagLink
	HasChildren bool
	Expanded    bool
	Depth       int
	Query       string
	Zoom        string
	ToggleURL   string
	ZoomURL     string
	WriteURL    string
	Count       int
	Children    []NodeView
}

// New fills the fields that come from the request.
func New(r *web.Request, title, nav string) Page {
	theme := r.CookieValue("theme")
	switch theme {
	case "light", "dark", "system":
	default:
		theme = "system"
	}
	path := r.URL.Path
	if r.URL.RawQuery != "" {
		path += "?" + r.URL.RawQuery
	}
	return Page{Title: title, Nav: nav, Path: path, Theme: theme}
}

// SafeNext keeps a theme redirect on this site.
func SafeNext(next string) string {
	if len(next) == 0 || next[0] != '/' || (len(next) > 1 && next[1] == '/') {
		return "/"
	}
	return next
}

// Missing renders the not-found page.
func Missing(r *web.Request) *web.Response {
	return web.View("notfound", New(r, "Not found", "")).WithStatus(http.StatusNotFound)
}
