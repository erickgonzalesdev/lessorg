package outline

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"app/org"
	"app/page"
	"app/wiki"
)

const cookieLife = 400 * 24 * time.Hour

type toggleInput struct {
	Depth string `json:"depth"`
	Q     string `json:"q"`
	Zoom  string `json:"zoom"`
}

type textInput struct {
	Source string `json:"source"`
	Parent string `json:"parent"`
	Title  string `json:"title"`
	Tags   string `json:"tags"`
	Body   string `json:"body"`
}

func Index(r *web.Request) *web.Response {
	return renderOutline(r, "", strings.TrimSpace(r.URL.Query().Get("q")), sets(r))
}

func Zoom(r *web.Request) *web.Response {
	return renderOutline(r, r.PathValue("id"), strings.TrimSpace(r.URL.Query().Get("q")), sets(r))
}

func Toggle(r *web.Request) *web.Response {
	in, err := r.Bind[toggleInput]()
	if err != nil {
		return web.Fail(err)
	}
	_, tree, err := load()
	if err != nil {
		return web.Fail(err)
	}
	node, ok := tree.Get(r.PathValue("id"))
	if !ok {
		return page.Missing(r)
	}
	state := sets(r)
	q := strings.TrimSpace(in.Q)
	zoom := strings.TrimSpace(in.Zoom)
	applyToggle(node, depthOf(in.Depth), q, state.open, state.closed)
	res := renderOutline(r, zoom, q, state)
	if !htmx(r) {
		res = web.Redirect(outlineURL(zoom, q)).WithStatus(http.StatusSeeOther)
	}
	return res.
		WithCookie(cookie.New("outline_open", formatSet(state.open), cookieLife)).
		WithCookie(cookie.New("outline_closed", formatSet(state.closed), cookieLife))
}

func Read(r *web.Request) *web.Response {
	_, tree, err := load()
	if err != nil {
		return web.Fail(err)
	}
	node, ok := tree.Get(r.PathValue("id"))
	if !ok {
		return page.Missing(r)
	}
	p := page.New(r, node.Title, "outline")
	p.Crumbs = readCrumbs(node)
	p.Heading = node.Title
	p.FileName = node.FileName()
	p.Todo = node.Todo
	p.Priority = node.Priority
	p.Tags = tagLinks(node.Tags)
	p.Body = org.Render(node.Body, tree.Title)
	p.EditURL = "/edit/" + escape(node.ID)
	p.NewURL = "/new?parent=" + escapeQuery(node.ID)
	for _, child := range node.Children {
		p.Children = append(p.Children, page.Crumb{
			Name: child.Title,
			URL:  "/z/" + escape(child.ID),
		})
	}
	return web.View("read", p)
}

func Edit(r *web.Request) *web.Response {
	_, tree, err := load()
	if err != nil {
		return web.Fail(err)
	}
	node, ok := tree.Get(r.PathValue("id"))
	if !ok {
		return page.Missing(r)
	}
	return web.View("edit", editPage(r, node, node.Source(), ""))
}

func Save(r *web.Request) *web.Response {
	in, err := r.Bind[textInput]()
	if err != nil {
		return web.Fail(err)
	}
	store, tree, err := load()
	if err != nil {
		return web.Fail(err)
	}
	node, ok := tree.Get(r.PathValue("id"))
	if !ok {
		return page.Missing(r)
	}
	if err := store.Update(node.ID, in.Source); err != nil {
		var shown org.Error
		if errors.As(err, &shown) && !errors.Is(err, org.ErrNotFound) {
			return web.View("edit", editPage(r, node, in.Source, shown.Error())).WithStatus(http.StatusUnprocessableEntity)
		}
		if errors.Is(err, org.ErrNotFound) {
			return page.Missing(r)
		}
		return web.Fail(err)
	}
	return web.Redirect("/read/" + escape(node.ID)).WithStatus(http.StatusSeeOther)
}

func New(r *web.Request) *web.Response {
	return web.View("new", newPage(r, strings.TrimSpace(r.URL.Query().Get("parent")), "", "", "", ""))
}

func Create(r *web.Request) *web.Response {
	in, err := r.Bind[textInput]()
	if err != nil {
		return web.Fail(err)
	}
	store, _, err := load()
	if err != nil {
		return web.Fail(err)
	}
	parent := strings.TrimSpace(in.Parent)
	id, err := store.Create(parent, in.Title, in.Body, org.ParseTags(in.Tags))
	if err != nil {
		var shown org.Error
		if errors.As(err, &shown) && !errors.Is(err, org.ErrNotFound) {
			p := newPage(r, parent, in.Title, in.Tags, in.Body, shown.Error())
			return web.View("new", p).WithStatus(http.StatusUnprocessableEntity)
		}
		if errors.Is(err, org.ErrNotFound) {
			return page.Missing(r)
		}
		return web.Fail(err)
	}
	return web.Redirect("/z/" + escape(id)).WithStatus(http.StatusSeeOther)
}

func Tags(r *web.Request) *web.Response {
	_, tree, err := load()
	if err != nil {
		return web.Fail(err)
	}
	p := page.New(r, "Tags", "tags")
	p.Heading = "Tags"
	for _, tag := range tree.TagCounts() {
		p.TagList = append(p.TagList, page.TagCount{Name: tag.Name, Count: tag.Count})
	}
	return web.View("tags", p)
}

func Tag(r *web.Request) *web.Response {
	_, tree, err := load()
	if err != nil {
		return web.Fail(err)
	}
	tag := r.PathValue("tag")
	nodes := tree.Tagged(tag)
	if len(nodes) == 0 {
		return page.Missing(r)
	}
	p := page.New(r, tag, "tags")
	p.Tag = tag
	p.Heading = tag
	for _, node := range nodes {
		links := ancestorCrumbs(node)
		links = append(links, page.Crumb{Name: node.Title, URL: "/read/" + escape(node.ID)})
		p.Paths = append(p.Paths, page.PathView{Links: links})
	}
	return web.View("tag", p)
}

type setPair struct {
	open   map[string]bool
	closed map[string]bool
}

func sets(r *web.Request) setPair {
	return setPair{
		open:   parseSet(r.CookieValue("outline_open")),
		closed: parseSet(r.CookieValue("outline_closed")),
	}
}

func renderOutline(r *web.Request, zoom, q string, state setPair) *web.Response {
	_, tree, err := load()
	if err != nil {
		return web.Fail(err)
	}
	var nodes []*org.Node
	p := page.New(r, "Outline", "outline")
	p.Query = q
	p.Action = outlineURL(zoom, "")
	p.Path = outlineURL(zoom, q)
	p.NewURL = "/new"
	if zoom == "" {
		nodes = tree.Roots
		p.Heading = "Outline"
		p.Empty = "This wiki has no headings yet."
		if q != "" {
			p.Empty = "No headings match."
		}
	} else {
		node, ok := tree.Get(zoom)
		if !ok {
			return page.Missing(r)
		}
		nodes = node.Children
		p.ShowHead = true
		p.Heading = node.Title
		p.Title = node.Title
		p.Crumbs = zoomCrumbs(node)
		p.Excerpt = org.PlainExcerpt(node.Body, 180)
		p.ReadURL = "/read/" + escape(node.ID)
		p.EditURL = "/edit/" + escape(node.ID)
		p.NewURL = "/new?parent=" + escapeQuery(node.ID)
		p.Empty = "Nothing under this heading yet."
		if q != "" {
			p.Empty = "No headings match."
		}
	}
	p.Nodes = buildNodes(nodes, 0, state.open, state.closed, q, zoom)
	return web.View("outline", p)
}

func editPage(r *web.Request, node *org.Node, source, msg string) page.Page {
	p := page.New(r, "Edit", "outline")
	p.Heading = node.Title
	p.Crumbs = readCrumbs(node)
	p.FileName = node.FileName()
	p.Source = source
	p.Error = msg
	p.ReadURL = "/read/" + escape(node.ID)
	return p
}

func newPage(r *web.Request, parent, title, tags, body, msg string) page.Page {
	p := page.New(r, "New heading", "new")
	p.ParentID = parent
	p.Source = body
	p.Heading = title
	p.Error = msg
	p.Tag = tags
	if parent != "" {
		if _, tree, err := load(); err == nil {
			if node, ok := tree.Get(parent); ok {
				p.ParentTitle = node.Title
				p.Crumbs = zoomCrumbs(node)
			}
		}
	}
	return p
}

func load() (*org.Store, *org.Tree, error) {
	store, err := wiki.Store()
	if err != nil {
		return nil, nil, err
	}
	tree, err := store.Tree()
	if err != nil {
		return nil, nil, err
	}
	return store, tree, nil
}

func htmx(r *web.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func escape(id string) string {
	return url.PathEscape(id)
}

func escapeQuery(id string) string {
	return url.QueryEscape(id)
}
