package ui

import (
	"strings"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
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

// bufferPos is a logical, rune-indexed position in a view buffer.
type bufferPos struct {
	line int
	col  int
}

func runeWidth(r rune) int {
	w := runewidth.RuneWidth(r)
	if w < 0 {
		return 0
	}
	return w
}

// runeIndexForDisplayCol converts a display column within runes to a rune
// offset clamped to the line bounds.
func runeIndexForDisplayCol(runes []rune, col int) int {
	if col <= 0 {
		return 0
	}
	acc := 0
	for i, r := range runes {
		w := runeWidth(r)
		if w == 0 {
			continue
		}
		if col < acc+w {
			if col == acc {
				return i
			}
			if col-acc >= (w+1)/2 {
				return i + 1
			}
			return i
		}
		acc += w
		if col == acc {
			return i + 1
		}
	}
	return len(runes)
}

// displayWidthOfRunes returns the terminal width of runes[from:to].
func displayWidthOfRunes(runes []rune) int {
	width := 0
	for _, r := range runes {
		width += runeWidth(r)
	}
	return width
}

// logicalChunk is one wrapped visual row within a logical line.
type logicalChunk struct {
	start int // inclusive rune index
	end   int // exclusive rune index
	width int
}

func wrapRunes(runes []rune, width int) []logicalChunk {
	if width <= 0 {
		return []logicalChunk{{start: 0, end: len(runes)}}
	}
	if len(runes) == 0 {
		return []logicalChunk{{0, 0, 0}}
	}
	var chunks []logicalChunk
	for start := 0; start < len(runes); {
		chunkWidth := 0
		end := start
		for end < len(runes) {
			rw := runeWidth(runes[end])
			if chunkWidth > 0 && chunkWidth+rw > width {
				break
			}
			if chunkWidth == 0 && rw > width {
				rw = width
			}
			chunkWidth += rw
			end++
			if chunkWidth >= width {
				break
			}
		}
		if end == start {
			end++
		}
		chunks = append(chunks, logicalChunk{start: start, end: end, width: chunkWidth})
		start = end
	}
	return chunks
}

// mapViewCellToBuffer maps a viewport cell (content-relative, excluding frame)
// to the nearest logical buffer line and rune offset, accounting for scroll
// origin, wrapping, and display widths.
func mapViewCellToBuffer(v *gocui.View, cellX, cellY int) bufferPos {
	lines := v.BufferLines()
	if len(lines) == 0 {
		return bufferPos{}
	}
	if cellX < 0 {
		cellX = 0
	}
	if cellY < 0 {
		cellY = 0
	}
	ox, oy := v.Origin()
	width, _ := v.Size()
	targetRow := cellY + oy

	if !v.Wrap {
		lineIdx := targetRow
		if lineIdx < 0 {
			lineIdx = 0
		}
		if lineIdx >= len(lines) {
			lineIdx = len(lines) - 1
		}
		runes := []rune(lines[lineIdx])
		col := cellX + ox
		return bufferPos{line: lineIdx, col: runeIndexForDisplayCol(runes, col)}
	}

	visualRow := 0
	for lineIdx, line := range lines {
		runes := []rune(line)
		chunks := wrapRunes(runes, width)
		for _, chunk := range chunks {
			if visualRow == targetRow {
				visible := runes[chunk.start:chunk.end]
				rel := runeIndexForDisplayCol(visible, cellX)
				return bufferPos{line: lineIdx, col: chunk.start + rel}
			}
			visualRow++
		}
	}
	// Click below all content: clamp to the end of the last logical line.
	last := len(lines) - 1
	return bufferPos{line: last, col: len([]rune(lines[last]))}
}
