package ui

import (
	"strings"
	"testing"

	"github.com/awesome-gocui/gocui"
	"github.com/gdamore/tcell/v2"
)

func helpBodyView(t *testing.T, g *gocui.Gui) *gocui.View {
	t.Helper()
	v, err := g.View("help")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func helpHeaderView(t *testing.T, g *gocui.Gui) *gocui.View {
	t.Helper()
	v, err := g.View("helpHeader")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func helpFooterView(t *testing.T, g *gocui.Gui) *gocui.View {
	t.Helper()
	v, err := g.View("helpFooter")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func sendHelpClick(t *testing.T, v *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := v.Dimensions()
	x := x0 + 1 + cellX
	y := y0 + 1 + cellY
	ts.SendMouseSync(x, y, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
}

func sendHelpMotion(t *testing.T, v *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := v.Dimensions()
	ts.SendMouseSync(x0+1+cellX, y0+1+cellY, tcell.ButtonNone, tcell.ModNone)
}

func TestHelpMenuDefaultTabChromeAndTabs(t *testing.T) {
	g, ts, _, _ := setupHelpMouseSim(t, "details", true, true)
	if helpPopupState.ActiveTab != "details" {
		t.Fatalf("default help tab = %q, want details", helpPopupState.ActiveTab)
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "help" {
		t.Fatalf("current view = %v, want help", cur)
	}
	body := helpBodyView(t, g)
	if !strings.Contains(body.Buffer(), "Copy the selected detail to the clipboard") {
		t.Fatalf("details help tab missing details binding: %q", body.Buffer())
	}
	if !strings.Contains(body.Buffer(), "Global") || !strings.Contains(body.Buffer(), "Quit the application") {
		t.Fatalf("details tab missing Global section: %q", body.Buffer())
	}
	if strings.Contains(body.Buffer(), "Show blame summary") {
		t.Fatal("details tab contains tasks-only binding")
	}
	header := helpHeaderView(t, g)
	headerBuf := header.Buffer()
	for _, want := range []string{"[Details]", "Tasks", "Global", "Search: type to filter"} {
		if !strings.Contains(headerBuf, want) {
			t.Fatalf("help header missing %q: %q", want, headerBuf)
		}
	}
	if len(helpTabHits) == 0 {
		t.Fatal("help header has no clickable tab hitboxes")
	}
	footer := helpFooterView(t, g)
	if !strings.Contains(footer.Buffer(), "[Close]") {
		t.Fatalf("help footer missing Close control: %q", footer.Buffer())
	}
	if !strings.Contains(footer.Buffer(), "Row 1/") {
		t.Fatalf("help footer missing row indicator: %q", footer.Buffer())
	}

	// Tab cycles to the next view and renders its bindings.
	ts.SendKeySync(gocui.KeyTab)
	if helpPopupState.ActiveTab != "logs" {
		t.Fatalf("Tab switched to %q, want logs", helpPopupState.ActiveTab)
	}
	if !strings.Contains(helpHeaderView(t, g).Buffer(), "[Logs]") {
		t.Fatalf("header after Tab = %q", helpHeaderView(t, g).Buffer())
	}
	if !strings.Contains(helpBodyView(t, g).Buffer(), "Clear all log entries") {
		t.Fatalf("logs tab missing logs bindings: %q", helpBodyView(t, g).Buffer())
	}
	// Left arrow goes back to details.
	ts.SendKeySync(gocui.KeyArrowLeft)
	if helpPopupState.ActiveTab != "details" {
		t.Fatalf("Left switched to %q, want details", helpPopupState.ActiveTab)
	}
	// Click the Global tab hitbox.
	var globalHit helpTabHit
	for _, hit := range helpTabHits {
		if hit.ID == "global" {
			globalHit = hit
		}
	}
	if globalHit.ID == "" {
		t.Fatalf("global tab not visible in hits: %+v", helpTabHits)
	}
	header = helpHeaderView(t, g)
	sendHelpClick(t, header, ts, globalHit.Start+1, 0)
	if helpPopupState.ActiveTab != "global" {
		t.Fatalf("Global tab click selected %q", helpPopupState.ActiveTab)
	}
	bodyBuf := helpBodyView(t, g).Buffer()
	if !strings.Contains(bodyBuf, "Show help / keybindings") || strings.Contains(bodyBuf, "Copy the selected detail") {
		t.Fatalf("Global tab body = %q", bodyBuf)
	}
}

func TestHelpMenuOriginTabMapping(t *testing.T) {
	cases := map[string]string{
		"tasks":         "tasks",
		"details":       "details",
		"logs":          "logs",
		"deleteDialog":  "delete",
		"sort":          "sort",
		"search":        "search",
		"commitSubject": "commit",
		"commitBody":    "commit",
		"commitFiles":   "commit",
		"branches":      "branches",
		"messageBox":    "global",
	}
	for origin, want := range cases {
		if got := helpTabForOrigin(origin); got != want {
			t.Fatalf("helpTabForOrigin(%q) = %q, want %q", origin, got, want)
		}
	}
	g, ts, _, _ := setupHelpMouseSim(t, "details", true, true)
	if helpPopupState.ActiveTab != "details" {
		t.Fatalf("unexpected initial tab %q", helpPopupState.ActiveTab)
	}
	// Left cycles back to Global (through Tasks), then Right cycles to Tasks.
	ts.SendKeySync(gocui.KeyArrowLeft)
	ts.SendKeySync(gocui.KeyArrowLeft)
	if helpPopupState.ActiveTab != "global" {
		t.Fatalf("Left twice selected %q, want global", helpPopupState.ActiveTab)
	}
	ts.SendKeySync(gocui.KeyArrowRight)
	if helpPopupState.ActiveTab != "tasks" {
		t.Fatalf("Right from global selected %q, want tasks", helpPopupState.ActiveTab)
	}
	_ = g
}

func TestHelpMenuLiveSearchAndEscOrder(t *testing.T) {
	g, ts, origin, before := setupHelpMouseSim(t, "details", true, true)
	// Typing filters live and works for global shortcut characters like 'q'.
	ts.SendStringAsKeys("copy")
	ts.WaitSync()
	if helpPopupState.Query != "copy" {
		t.Fatalf("query = %q, want copy", helpPopupState.Query)
	}
	bodyBuf := helpBodyView(t, g).Buffer()
	if !strings.Contains(bodyBuf, "Copy the selected detail to the clipboard") {
		t.Fatalf("filtered help body missing match: %q", bodyBuf)
	}
	if strings.Contains(bodyBuf, "Move down") {
		t.Fatalf("filtered help body still contains non-match: %q", bodyBuf)
	}
	if !strings.Contains(helpHeaderView(t, g).Buffer(), "Search: copy") {
		t.Fatalf("header missing search query: %q", helpHeaderView(t, g).Buffer())
	}

	// Backspace edits the live query.
	ts.SendKeySync(gocui.KeyBackspace)
	if helpPopupState.Query != "cop" {
		t.Fatalf("after backspace query = %q, want cop", helpPopupState.Query)
	}

	// Search filters only the active tab (tasks-only binding gives no match).
	ts.SendKeySync(gocui.KeyEsc)
	if !helpPopupState.Active || helpPopupState.Query != "" {
		t.Fatalf("first Esc did not clear query: active=%v query=%q", helpPopupState.Active, helpPopupState.Query)
	}
	ts.SendStringAsKeys("blame summary")
	ts.WaitSync()
	if helpPopupState.Query != "blame summary" {
		t.Fatalf("query = %q, want blame summary", helpPopupState.Query)
	}
	if len(helpFiltered) != 0 {
		t.Fatalf("tasks-only query matched details tab: %+v", helpFiltered)
	}
	if !strings.Contains(helpBodyView(t, g).Buffer(), "No matching shortcuts") {
		t.Fatalf("no-match body = %q", helpBodyView(t, g).Buffer())
	}
	if !strings.Contains(helpFooterView(t, g).Buffer(), "0/0") {
		t.Fatalf("no-match footer = %q", helpFooterView(t, g).Buffer())
	}
	// Up/Down on empty results is a safe no-op.
	ts.SendKeySync(gocui.KeyArrowDown)

	// Typing 'q' and '?' enters search rather than quitting/opening help.
	ts.SendKeySync(gocui.KeyEsc)
	ts.SendStringAsKeys("q?")
	ts.WaitSync()
	if helpPopupState.Query != "q?" || !helpPopupState.Active {
		t.Fatalf("shortcut chars did not filter: active=%v query=%q", helpPopupState.Active, helpPopupState.Query)
	}
	ts.SendKeySync(gocui.KeyEsc)
	if !helpPopupState.Active || helpPopupState.Query != "" {
		t.Fatalf("Esc with query did not clear only: %v %q", helpPopupState.Active, helpPopupState.Query)
	}
	ts.SendKeySync(gocui.KeyEsc)
	if helpPopupState.Active {
		t.Fatal("second Esc did not close help")
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
		t.Fatalf("focus after close = %v", cur)
	}
	if cx, cy := origin.Cursor(); cx != before.cx || cy != before.cy {
		t.Fatalf("origin cursor = %d,%d, want %d,%d", cx, cy, before.cx, before.cy)
	}
}

func TestHelpMenuNavigationPageAndScrollVisibility(t *testing.T) {
	g, ts, _, _ := setupHelpMouseSim(t, "tasks", true, true)
	if len(helpFiltered) < helpBodyRows {
		t.Fatalf("tasks help content too short for scroll test: entries=%d bodyRows=%d", len(helpFiltered), helpBodyRows)
	}
	body := helpBodyView(t, g)
	if helpPopupState.Selected != 0 || helpPopupState.ScrollTop != 0 {
		t.Fatalf("initial selected=%d scroll=%d", helpPopupState.Selected, helpPopupState.ScrollTop)
	}
	// Down moves selection and keeps it visible.
	ts.SendKeySync(gocui.KeyArrowDown)
	if helpPopupState.Selected != 1 {
		t.Fatalf("Down selected = %d, want 1", helpPopupState.Selected)
	}
	// End jumps to last entry and scrolls.
	ts.SendKeySync(gocui.KeyEnd)
	last := len(helpFiltered) - 1
	if helpPopupState.Selected != last {
		t.Fatalf("End selected = %d, want %d", helpPopupState.Selected, last)
	}
	if helpPopupState.ScrollTop <= 0 {
		t.Fatalf("End did not scroll, scrollTop=%d", helpPopupState.ScrollTop)
	}
	if !helpVisibleSelected() {
		t.Fatalf("last entry not visible: row=%d scroll=%d body=%d", helpEntryStarts[last], helpPopupState.ScrollTop, helpBodyRows)
	}
	if !strings.Contains(helpFooterView(t, g).Buffer(), "Row") {
		t.Fatalf("footer missing row indicator: %q", helpFooterView(t, g).Buffer())
	}
	// Home returns top.
	ts.SendKeySync(gocui.KeyHome)
	if helpPopupState.Selected != 0 || helpPopupState.ScrollTop != 0 {
		t.Fatalf("Home selected=%d scroll=%d", helpPopupState.Selected, helpPopupState.ScrollTop)
	}
	// PageDown advances selection and scroll.
	ts.SendKeySync(gocui.KeyPgdn)
	if helpPopupState.Selected <= 0 {
		t.Fatalf("PgDn selected = %d, want > 0", helpPopupState.Selected)
	}
	if !helpVisibleSelected() {
		t.Fatal("PgDn left selected entry offscreen")
	}
	afterPage := helpPopupState.Selected
	ts.SendKeySync(gocui.KeyPgup)
	if helpPopupState.Selected >= afterPage {
		t.Fatalf("PgUp selected = %d, want < %d", helpPopupState.Selected, afterPage)
	}
	// Wheel over body moves selection and keeps popup open.
	beforeSel := helpPopupState.Selected
	x0, y0, _, _ := body.Dimensions()
	ts.SendMouseSync(x0+2, y0+2, tcell.WheelDown, tcell.ModNone)
	if helpPopupState.Selected != beforeSel+1 {
		t.Fatalf("wheel selected=%d, want %d", helpPopupState.Selected, beforeSel+1)
	}
	if !helpVisibleSelected() {
		t.Fatal("wheel left selected entry offscreen")
	}
	if _, err := g.View("help"); err != nil {
		t.Fatal("wheel closed help popup")
	}
}

func helpVisibleSelected() bool {
	if helpPopupState.Selected < 0 || helpPopupState.Selected >= len(helpEntryStarts) {
		return false
	}
	row := helpEntryStarts[helpPopupState.Selected]
	return row >= helpPopupState.ScrollTop && row < helpPopupState.ScrollTop+helpBodyRows
}

func TestHelpMenuMouseHoverRowClickAndTabClick(t *testing.T) {
	g, ts, _, _ := setupHelpMouseSim(t, "details", true, true)
	body := helpBodyView(t, g)
	// Hover the second entry's first visual row.
	if len(helpEntryStarts) < 3 {
		t.Fatal("not enough entries for hover test")
	}
	entry := 1
	row := helpEntryStarts[entry]
	if row >= helpBodyRows {
		t.Fatal("target hover entry not visible")
	}
	sendHelpMotion(t, body, ts, 2, row)
	if helpPopupState.HoverEntry != entry {
		t.Fatalf("hover entry = %d, want %d", helpPopupState.HoverEntry, entry)
	}
	if helpPopupState.Selected != 0 {
		t.Fatalf("hover changed selection to %d", helpPopupState.Selected)
	}
	if _, err := g.View("help"); err != nil {
		t.Fatal("hover closed help popup")
	}
	// Clicking a content row selects/highlights it but does not activate or close.
	clickEntry := 2
	clickRow := helpEntryStarts[clickEntry] - helpPopupState.ScrollTop
	if clickRow < 0 || clickRow >= helpBodyRows {
		t.Fatal("click target not visible")
	}
	sendHelpClick(t, body, ts, 2, clickRow)
	if helpPopupState.Selected != clickEntry {
		t.Fatalf("body click selected = %d, want %d", helpPopupState.Selected, clickEntry)
	}
	if _, err := g.View("help"); err != nil {
		t.Fatal("body row click closed help popup")
	}
	// Clicking the search line in the header is also a no-op.
	header := helpHeaderView(t, g)
	sendHelpClick(t, header, ts, 2, 1)
	if _, err := g.View("help"); err != nil {
		t.Fatal("header search click closed help popup")
	}
}

func TestHelpMenuWrappingAndResponsiveLayout(t *testing.T) {
	// Long descriptions wrap to requested width.
	lines := wrapHelpText("Show a very long description that should wrap cleanly across multiple lines", 18)
	if len(lines) < 2 {
		t.Fatalf("wrapped lines = %v, want multiple", lines)
	}
	for _, line := range lines {
		if displayWidth(line) > 18 {
			t.Fatalf("line %q width = %d > 18", line, displayWidth(line))
		}
	}
	// Narrow layout stacks keys above wrapped description.
	entries := []helpItem{{
		Section:     "Details",
		KeysPlain:   "ctrl+l",
		KeysStyled:  "ctrl+l",
		Description: "A long description that wraps in a narrow help popup width",
	}}
	helpPopupState.Selected = 0
	helpPopupState.HoverEntry = -1
	rows, starts := buildHelpVisualRows(entries, 24)
	if len(starts) != 1 || starts[0] != 1 {
		t.Fatalf("narrow rows starts = %v, want [1]", starts)
	}
	if len(rows) < 3 {
		t.Fatalf("narrow wrapped rows = %d, want header+entry+continuation", len(rows))
	}
	for _, row := range rows {
		if displayWidth(row.Plain) > 24 {
			t.Fatalf("narrow row %q width %d > 24", row.Plain, displayWidth(row.Plain))
		}
	}

	// Responsive popup uses most of the screen and keeps header/body/footer
	// stacked inside the outer frame without overlap.
	g, _, _, _ := setupHelpMouseSim(t, "details", true, true)
	maxX, maxY := g.Size()
	frame, err := g.View("helpFrame")
	if err != nil {
		t.Fatal(err)
	}
	fx0, fy0, fx1, fy1 := frame.Dimensions()
	width := fx1 - fx0
	height := fy1 - fy0
	if width < maxX*8/10-2 || height < maxY*8/10-2 {
		t.Fatalf("popup size %dx%d not responsive for screen %dx%d", width, height, maxX, maxY)
	}
	header := helpHeaderView(t, g)
	body := helpBodyView(t, g)
	footer := helpFooterView(t, g)
	_, hy0, _, hy1 := header.Dimensions()
	_, by0, _, by1 := body.Dimensions()
	_, fy0v, _, fy1v := footer.Dimensions()
	if !(hy0 < by0 && hy1 <= by0+1 && by1 <= fy0v+1 && fy1v <= fy1) {
		t.Fatalf("help regions overlap: header=%d..%d body=%d..%d footer=%d..%d frameY=%d..%d",
			hy0, hy1, by0, by1, fy0v, fy1v, fy0, fy1)
	}
}
