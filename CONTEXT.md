# lessorg — Project Context

You are building a **self-hosted wiki** based on the lessweb design system and stack.

The wiki uses **org-mode** as its primary language for writing and structuring information. Its defining feature is a fluid, hierarchical, zoomable view of the entire body of knowledge. Users navigate by expanding, collapsing, zooming into, and zooming out of the outline rather than by following links between independent pages.

Follow the user's design preferences: **Geist** sans-serif as the primary font, **Instrument Serif** for long-form reading, Swiss style (precise, grid-based, high-contrast, minimal). The visual language is the same as lessweb.

## Relationship to lessweb

lessorg is not a fork that changes the aesthetic. It is a new application that reuses the design tokens, base CSS, typography, layout principles, and technical stack of lessweb. When in doubt about visual or interaction style, prefer the decisions already made in lessweb.

## Inspirations

The list is in the README. When one is added:

1. Read it.
2. Change the product where it contradicts a decision that is still open.
3. Write the pass in `design/NOTES.md`: what changed, and what stayed because it would make the outline or the reader worse.

A decision already recorded there stays unless the new inspiration is the reason to reopen it.

## Core Principles

1. **The outline is the interface** — Hierarchy is visible at every scale. Users should always know where they are in the tree and be able to move up or down freely.
2. **Justification** — Every pixel must have a reason.
3. **Typographic dominance** — Hierarchy comes from size, weight, and spacing, not from boxes, shadows, or icons.
4. **Content first** — The interface frames the knowledge. Do not compete with the text.
5. **Progressive enhancement** — Semantic HTML works without JavaScript. HTMX adds interactivity.
6. **Keyboard first** — Outline navigation (expand, collapse, zoom, move between siblings) must be comfortable from the keyboard.
7. **Density where useful, space where reading** — The tree view can be dense. Opened content gets comfortable measure and line height.
8. **Restraint** — Limited palette. Prefer near-monochrome.
9. **Plain text remains valid** — `.org` files should stay readable and editable in Emacs or any text editor. The web UI is a view and an editor on top of that structure, not a replacement that locks the data.
10. **Zoom is a first-class action** — Zooming into a node and zooming out are as important as expanding and collapsing.

## Hierarchical Navigation

The primary view is a tree of the entire wiki (or of the current zoomed root).

- Headings form the nodes.
- Expanding a node reveals its children.
- Zooming into a node makes that node the new root. The previous path becomes a breadcrumb trail of clickable ancestors.
- Zooming out returns to a parent. The trail shortens.
- The current path is always shown.
- Filters and search apply to the visible tree and preserve hierarchical context (matching nodes still show their path).

This view should feel fluid and dynamic. Transitions are minimal (or none). State is preserved so that expanding one branch does not reset others unless the user chooses to.

## Org-mode Integration

- Source of truth: `.org` files on disk, in the wiki directory and its subdirectories. A directory is not a heading. The outline is the headings in those files.
- Parsing must respect standard org-mode heading levels, tags (`:tag1:tag2:`), properties (`:PROPERTIES:` drawers), and basic links.
- The editor should present org structure clearly. At minimum, a textarea that preserves the syntax. Preferably a structured editor that lets the user work with headings, tags, and content without fighting the markup, while still writing valid org underneath.
- Rendering converts org to HTML for reading, preserving the outline hierarchy in the DOM so that the tree view can be built from it.
- TODOs, priorities, and timestamps are supported but not required for the core hierarchical experience.

## Categorical Views

Tags and properties provide secondary, cross-cutting indexes.

- A tag view lists every node carrying that tag, still showing its hierarchical path.
- Users can filter the current tree by tag or property.
- Categories do not replace the hierarchy; they are another way to enter or filter it.

## Visual Language

Reuse lessweb tokens and base styles.

- Primary font: Geist.
- Reading font: Instrument Serif.
- Monospace: Geist Mono for org markup, tags, and technical data.
- The tree itself uses size, weight, and indentation for hierarchy. Avoid heavy borders or icons. A subtle marker or change in weight indicates expand/collapse state and the current path.
- Where you are is a tree of plain text links: the open branch, and the headings beside it.

## Stack and Structure

- Go 1.27+, Laravel for Go, HTMX. The org directory is the only store. There is no database copy of the headings.
- Org files live under a configurable directory (e.g. `storage/org/`).
- Handlers build the current zoomed tree from the parsed outline and return HTML fragments for HTMX swaps.
- Keyboard shortcuts for outline actions live in a small amount of progressive JS; the tree must remain usable without it.

## What to Avoid

- Turning the wiki into a conventional page-and-link system where hierarchy is only visible in a sidebar.
- Client-side frameworks that take over the outline rendering.
- Locking content into a database format that cannot be exported as clean org-mode.
- Decorative icons, shadows, or dense chrome that competes with the tree.
- Any visual language that would not feel at home next to the lessweb library or reader.

## Deliverables Expected

When implementing:

1. Org parser / tree builder that can produce a navigable outline from `.org` files.
2. Zoomable tree view as the primary page, with HTMX for expand/collapse and zoom.
3. Org editor (initially simple, later more structured).
4. Reading view for a focused heading that still shows its place in the outline.
5. Tag/category indexes that preserve hierarchical context.
6. Design notes that record decisions about outline density, zoom behavior, and org fidelity.

## Tone

Write code and comments that are clear and concise. Prefer readability over cleverness. The resulting interface should feel like a precise instrument for navigating and refining a body of structured knowledge.

When generating UI, always ask: "Does this make the outline clearer and more navigable, and would it feel at home next to the lessweb reader?"
