# lessorg

Self-hosted wiki software based on [lessweb](https://github.com/erickgonzalesdev/lessweb).

lessorg uses **org-mode** markup and an org-mode-style editor for writing and structuring the wiki. It is highly focused on the hierarchical and categorical structure of the entire body of information. The primary interface is a dynamic, zoomable outline of the whole knowledge base: expand, collapse, zoom into a subtree (that subtree becomes the current root), and zoom back out freely and fluidly.

The aesthetic and stack stay those of lessweb: minimal, suckless, typographic, server-rendered HTML with HTMX.

## Philosophy

Quality software with a focus on simplicity, clarity, and frugality. The wiki is a tool for thinking in outlines.

- Every element earns its place.
- Typography and whitespace create hierarchy.
- Content first. The interface frames the knowledge rather than competing with it.
- Progressive enhancement. Server-rendered HTML is the foundation.
- Keyboard-friendly. Outline navigation is first-class.
- Tool-like, not product-like.
- Swiss precision: consistent spacing, clear alignment, high contrast, restrained palette.
- The structure is the interface. Hierarchy is visible and navigable at every scale.

Fonts: **Geist** (sans) primary, **Instrument Serif** for long-form reading.

## Inspirations

- [lessweb](https://github.com/erickgonzalesdev/lessweb) — the visual language and the stack.
- [werc](https://werc.cat-v.org/) — a site is files and directories. No database. The page is the content.

Adding a name here means reading it and changing the decisions it contradicts. The pass is written in `design/NOTES.md`. A decision stays when changing it would make the outline or the reader worse.

## Core Ideas

### Org-mode as the language of structure

Pages and sections are written in org-mode syntax:

- Headings (`*`, `**`, `***`…) form the tree.
- Tags, properties, and drawers carry categorical and metadata information.
- Links, TODOs, and timestamps are first-class.
- Plain text files remain readable and editable outside the web UI (Emacs, or any editor).

The web editor is that syntax. Edit is the heading and everything under it. Write is an org fragment: the first line is a heading, and deeper stars stay deeper.

### Hierarchical zoom as the primary view

The default view of the wiki is the entire body of knowledge as an interactive outline:

- Expand and collapse any node.
- Zoom into a heading: that heading and its descendants become the visible root; ancestors appear as a clickable path.
- Zoom out by selecting an ancestor.
- Where you are is a tree. The open branch is the path, and the headings beside it are where you can go.
- Search filters the visible tree without losing the surrounding structure.

This is not a folder browser or a flat page list. It is a fluid map of the outline.

### Categorical views

Hierarchy is primary. Categories (tags, properties, custom classifications) are secondary indexes that cut across the tree. A categorical view still shows the hierarchical context of each matching node.

### Self-hosted and simple

Single process. The `.org` files are the only copy of the wiki, including files in subdirectories. A directory is not a heading. No external services required. Deploy the same way as lessweb.

## Stack

Inherits from lessweb:

- [Laravel for Go](https://laravel.com/go/docs) for routing, views, sessions, and CSRF. Go 1.27 or newer.
- [HTMX](https://htmx.org/) on server-rendered `html/template` views.
- Custom CSS. Geist and Instrument Serif. No CSS framework.

There is no database behind the headings. Accounts and a search index can wait.

Org parsing and rendering will use a Go org-mode library or a carefully constrained subset that stays compatible with Emacs org-mode.

## Run

Go 1.27 or newer.

```
cp .env.example .env
go run . key:generate
go run .
```

Open http://127.0.0.1:8000. The wiki is the `.org` files in `storage/org` (`ORG_DIR` overrides that). `go test ./...` runs the parser and the outline.

## Railway

`.railway/railway.go` is the project: the `lessorg` service, built from this repo on `main`, and a volume mounted at `/data`. The volume is the outline. It attaches to one instance.

From a checkout of `main`, after `railway login`:

```
railway config plan
railway config apply
```

Apply this in a new Railway project. The file describes the whole project, so an apply in a project that already has other services would plan to remove them.

The process listens on `PORT`, trusts Railway's proxy, and serves `/up` for the health check. A generated `*.up.railway.app` hostname is accepted. Generate a public domain for the service. When `APP_URL` is empty or still points at localhost, the app uses `RAILWAY_PUBLIC_DOMAIN`. A domain of your own belongs in `APP_URL`. CSS, fonts, and scripts are compiled into the binary. The first boot copies the sample outline onto an empty volume and, when `APP_KEY` is unset, writes one there so cookies survive the next deploy. Set `APP_KEY` yourself when you want a key that outlives the volume. `ORG_DIR` still overrides the mount path.

## Repository Structure

```
lessorg/
├── main.go
├── bootstrap/
├── routes/
├── handlers/
├── org/                  # parsing, tree, file writes
├── resources/views/
├── public/static/        # links to design/ and static/
├── design/               # tokens, base CSS, notes
├── storage/org/          # the wiki
├── CONTEXT.md
└── README.md
```

## Status

The outline, reader, editor, and tag index run from org files, including files in subdirectories. Accounts and a separate search index are not in this cut. Decisions are in `design/NOTES.md`.

## License

MIT.
