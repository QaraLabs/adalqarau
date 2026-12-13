// Common definitions for all sections

// ── Toggle this to show/hide revision highlights ──────────────────────────────
#let show-changes = false
// ─────────────────────────────────────────────────────────────────────────────

// Highlights revised text in yellow when show-changes = true; renders normally otherwise.
#let changed(content) = if show-changes {
  highlight(fill: rgb("#fef08a"), content)
} else {
  content
}

// Highlight function for AdalQarau data that needs to be updated
#let aq(content) = text(fill: rgb("#dc2626"))[#content]
