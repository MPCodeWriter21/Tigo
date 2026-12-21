package ui

import (
	"strings"

	"github.com/awesome-gocui/gocui"
	"github.com/mattn/go-runewidth"

	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

// hitSpan is a half-open range of display columns [Start, End).
type hitSpan struct {
	Start int
	End   int
}

func (s hitSpan) contains(col int) bool {
	return col >= s.Start && col < s.End
}

// stripANSI removes terminal SGR sequences so hit testing works on visible
// text even when callers supply styled strings.
func stripANSI(s string) string {
	return utils.AllANSIRegex.ReplaceAllString(s, "")
}

// displayWidth returns the terminal cell width of s, ignoring ANSI sequences.
func displayWidth(s string) int {
	return runewidth.StringWidth(stripANSI(s))
}

// spanAfterToken locates token plus an optional following label in line and
// returns its display-column span. The match is case-sensitive.
func spanAfterToken(line, token, label string) (hitSpan, bool) {
	clean := stripANSI(line)
	idx := strings.Index(clean, token)
	if idx < 0 {
		return hitSpan{}, false
	}
	end := idx + len(token)
	if label != "" {
		rest := clean[end:]
		if strings.HasPrefix(rest, " "+label) {
			end += 1 + len(label)
		}
	}
	startCol := displayWidth(clean[:idx])
	endCol := startCol + displayWidth(clean[idx:end])
	return hitSpan{Start: startCol, End: endCol}, true
}

// mouseViewCell returns the pointer cell relative to the viewport content
// origin (not including origin scroll) when the last mouse event is inside v.
func mouseViewCell(g *gocui.Gui, v *gocui.View) (int, int, bool) {
	if g == nil || v == nil {
		return 0, 0, false
	}
	mx, my := g.MousePosition()
	if mx < 0 || my < 0 {
		return 0, 0, false
	}
	x0, y0, x1, y1 := v.Dimensions()
	if mx <= x0 || mx >= x1 || my <= y0 || my >= y1 {
		return 0, 0, false
	}
	return mx - x0 - 1, my - y0 - 1, true
}

// clickCell returns the clicked viewport cell, preferring the last pointer
// position when it lies inside v and falling back to the view cursor for
// direct handler calls in tests.
func clickCell(g *gocui.Gui, v *gocui.View) (int, int) {
	if x, y, ok := mouseViewCell(g, v); ok {
		return x, y
	}
	return v.Cursor()
}

// deleteDialogButtons computes the visible hitboxes for the delete dialog
// controls from its displayed first line.
func deleteDialogButtons(line string) (confirm, cancel hitSpan, hasConfirm, hasCancel bool) {
	confirm, hasConfirm = spanAfterToken(line, "[Enter]", "Delete")
	cancel, hasCancel = spanAfterToken(line, "[Esc]", "Cancel")
	return
}
