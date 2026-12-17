package ui

import (
	"strings"
	"testing"
	"time"
)

func TestActionBarChipsAndHitTesting(t *testing.T) {
	text, chips := buildActionBarText(true)
	if len(chips) != len(actionBarItems) {
		t.Fatalf("chips = %d, want %d", len(chips), len(actionBarItems))
	}
	if !strings.Contains(text, "[d Delete]") {
		t.Fatalf("action bar text = %q, want Delete chip", text)
	}
	for _, chip := range chips {
		found, ok := hitActionChip(chips, chip.Start)
		if !ok || found.Key != chip.Key {
			t.Fatalf("hit at start %d = %+v, %v; want %s", chip.Start, found, ok, chip.Key)
		}
		found, ok = hitActionChip(chips, chip.End)
		if !ok || found.Key != chip.Key {
			t.Fatalf("hit at end %d = %+v, %v; want %s", chip.End, found, ok, chip.Key)
		}
	}
	if _, ok := hitActionChip(chips, -1); ok {
		t.Fatal("hit at negative column unexpectedly matched")
	}
	if _, ok := hitActionChip(chips, len([]rune(text))+5); ok {
		t.Fatal("hit past bar unexpectedly matched")
	}
}

func TestActionBarKeyboardOnlyHidesChips(t *testing.T) {
	text, chips := buildActionBarText(false)
	if len(chips) != 0 {
		t.Fatalf("mouse-disabled chips = %d, want 0", len(chips))
	}
	if strings.Contains(text, "[") {
		t.Fatalf("mouse-disabled bar = %q, must not show bracketed chips", text)
	}
}

func TestLayoutContextMenuClampsToScreenEdges(t *testing.T) {
	x0, y0, x1, y1 := layoutContextMenu(78, 23, 20, 8, 80, 24)
	if x0 < 0 || y0 < 0 {
		t.Fatalf("menu origin = (%d,%d), want non-negative", x0, y0)
	}
	if x1 > 79 {
		t.Fatalf("menu x1 = %d, want <= 79", x1)
	}
	if y1 > 23 {
		t.Fatalf("menu y1 = %d, want <= 23", y1)
	}
	if x1-x0 != 20 || y1-y0 != 8 {
		t.Fatalf("menu size = %dx%d, want 20x8", x1-x0, y1-y0)
	}

	// Anchor in the middle keeps its position.
	x0, y0, _, _ = layoutContextMenu(10, 5, 20, 8, 80, 24)
	if x0 != 10 || y0 != 5 {
		t.Fatalf("middle menu origin = (%d,%d), want (10,5)", x0, y0)
	}

	// Tiny screen never returns negative or outside bounds.
	x0, y0, x1, y1 = layoutContextMenu(2, 2, 20, 8, 5, 4)
	if x0 < 0 || y0 < 0 || x1 > 4 || y1 > 3 {
		t.Fatalf("tiny menu = (%d,%d,%d,%d), want inside 0..4 x 0..3", x0, y0, x1, y1)
	}
}

func TestIsDoubleClickWindow(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !isDoubleClick(base.Add(200*time.Millisecond), base, 2, 2, doubleClickWindow) {
		t.Fatal("click inside window on same row should be double click")
	}
	if isDoubleClick(base.Add(doubleClickWindow+time.Millisecond), base, 2, 2, doubleClickWindow) {
		t.Fatal("click outside window should not be double click")
	}
	if isDoubleClick(base.Add(100*time.Millisecond), base, 3, 2, doubleClickWindow) {
		t.Fatal("click on different row should not be double click")
	}
	if isDoubleClick(base.Add(100*time.Millisecond), time.Time{}, 2, 2, doubleClickWindow) {
		t.Fatal("first click should not be double click")
	}
}

func TestContextMenuDisabledAndDangerItems(t *testing.T) {
	items := taskContextMenuItems()
	var hasDeleteDanger, hasDisabled bool
	for _, item := range items {
		if item.Label == "Delete" && item.Danger {
			hasDeleteDanger = true
		}
		if item.Disabled {
			hasDisabled = true
		}
	}
	if !hasDeleteDanger {
		t.Fatal("Delete item missing danger styling")
	}
	if !hasDisabled {
		t.Fatal("context menu should include a disabled item")
	}
}
