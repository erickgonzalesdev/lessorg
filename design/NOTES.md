# lessorg

Decisions for the outline. The running pages are the check: if a rule makes the outline or the reader worse, the rule loses.

## What this cut is

The wiki is a directory of `.org` files (`storage/org`, or `ORG_DIR`). That directory is the only copy of the headings. Search, tags, and the tree are read from those files on each request. PocketBase is not in this cut: accounts and a separate search index can wait until the outline is the habit.

## Outline

The home page is the whole forest. The first level starts open, so the shape is visible. Deeper headings stay closed until opened. Open and closed sets live in two cookies, so one branch can move without resetting the others.

A heading's title zooms. That heading becomes the root, and its ancestors are the path. The path is the way back. Expand and collapse stay on the marker, not on the title.

Filter matches a heading's title, text, todo, or tags. A match keeps its parents and hides the rest. The path is the point of the filter.

The tree is dense: one line a heading, indent for depth, weight 560 when a heading has children. Tags are the same monospace chips as lessweb. No icons.

## Reading

Reading is a separate page. The title and the text use Instrument Serif at the 66ch measure. The path above it is still the outline, in Geist. A heading with children lists them under the text as zoom links.

Org on that page is a small subset: paragraphs, lists, `*bold*`, `/italic/`, `=code=`, `#+BEGIN_SRC`, `#+BEGIN_QUOTE`, `http` links, and `id:` links. Anything else stays text. HTML in the file is escaped.

## Editing

Edit shows the heading line and its own text, including the properties drawer, in Geist Mono. Child headings are not in the box, and a save does not rewrite them. The first line must keep the same number of stars.

`CUSTOM_ID` is the address of a heading. Sample files set one on every heading so links survive a retitle. A heading without one is addressed by its slug, under its parent's id.

New heading either starts a file or is inserted as the last child of the heading you zoomed. The text of a new heading may not contain another heading; that belongs to New heading again.

## What is left out

No accounts, no PocketBase, no drag-and-drop, no refile command, no full Emacs org. The keyboard is progressive. The forms work without it.
