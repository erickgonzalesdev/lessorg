# lessorg

Decisions for the outline. The running pages are the check: if a rule makes the outline or the reader worse, the rule loses.

## What this cut is

The wiki is `.org` files in `storage/org` (`ORG_DIR`), including files in subdirectories. That directory is the only copy of the headings. Search, tags, and the tree are read from those files on each request. A directory is not a heading. PocketBase is not in this cut: accounts and a separate search index can wait until the outline is the habit.

## Inspirations

The list is in the README. Adding one means reading it, changing what it contradicts, and writing the pass here. A change that makes the outline or the reader worse does not land.

### werc

werc is a site made of files and directories, with no database, and the page is the content.

- A `.org` file in a subdirectory is part of the outline. Hidden files and hidden directories are not. The directory name does not become a heading. The tree stays the headings, because a folder browser would make the outline worse.
- There is no second copy of the headings. The stack does not include a database.
- HTML typed into a file stays text. The reader shows the org.

## Outline

The home page is the whole forest, drawn from the top down. A line on the left marks depth. The first two levels start open, so a heading and the row under it are on the page. Deeper headings start closed, and a closed heading shows how many children it has. Open and closed sets live in two cookies, so one branch can move without resetting the others.

Where you are is a tree, not a line of names. The open branch is the path from the outline down to the heading. The other headings at each step are where you can go instead. j and k move. l steps into the first child, opening it when it is closed. h steps back to the parent. Enter on a title still zooms: that heading becomes the root, and the tree keeps its siblings and the rest of the forest. Expand and collapse stay on the marker, not on the title.

Filter matches a heading's title, text, todo, or tags. A match keeps its parents and hides the rest. The path is the point of the filter.

The tree is dense: one line a heading, indent for depth, weight 560 when a heading has children. Tags are the same monospace chips as lessweb. No icons.

## Reading

Reading is a separate page. The title and the text use Instrument Serif at the 66ch measure. The tree above it is still the outline, in Geist, with the heading you are reading and the headings you can open from there.

Org on that page is a small subset: paragraphs, lists, `*bold*`, `/italic/`, `=code=`, `#+BEGIN_SRC`, `#+BEGIN_QUOTE`, `http` links, and `id:` links. Anything else stays text. HTML in the file is escaped.

## Editing

Edit shows the heading and everything under it, in Geist Mono. Saving replaces that span. The first line must keep the same number of stars. A later heading in the box has to be deeper. A sibling is written from the parent.

`CUSTOM_ID` is the address of a heading. Sample files set one on every heading so links survive a retitle. A heading without one is addressed by its slug, under its parent's id.

Write is an org fragment. At the top it becomes a new file. Under a heading, the shallowest stars become that heading's child and deeper stars keep their relative depth. A missing id is filled in. Text that does not start with a heading is refused.

## What is left out

No accounts, no PocketBase, no drag-and-drop, no refile command, no full Emacs org. The keyboard is progressive. The forms work without it.
