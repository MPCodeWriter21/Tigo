package theme

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

func testPalette() Palette {
	return Palette{
		Name:        "test",
		Description: "test",
		Background:  "#112233",
		Foreground:  "#445566",
		Accent:      "#778899",
		Muted:       "#aabbcc",
		Border:      "#123456",
		Selection:   "#223344",
		Selected:    "#334455",
		Error:       "#ff0000",
		Success:     "#00ff00",
		Warning:     "#ffff00",
	}
}

func TestNewStylesPaintsPaletteColors(t *testing.T) {
	palette := testPalette()
	styles := NewStyles(palette)

	if !strings.Contains(styles.Screen.Code(), "48;2;17;34;51") {
		t.Fatalf("Screen background code = %q, want palette background RGB", styles.Screen.Code())
	}
	if !strings.Contains(styles.Screen.Code(), "38;2;68;85;102") {
		t.Fatalf("Screen foreground code = %q, want palette foreground RGB", styles.Screen.Code())
	}
	if !strings.Contains(styles.Selected.Code(), "48;2;51;68;85") {
		t.Fatalf("Selected background code = %q, want palette selected RGB", styles.Selected.Code())
	}
	if !strings.Contains(styles.SearchMatch.Code(), "48;2;255;255;0") || !strings.Contains(styles.SearchMatch.Code(), "38;2;17;34;51") {
		t.Fatalf("SearchMatch code = %q, want warning bg and background fg", styles.SearchMatch.Code())
	}

	// Every derived style must explicitly paint both foreground and background.
	value := reflect.ValueOf(styles)
	typ := value.Type()
	for i := 0; i < value.NumField(); i++ {
		field := value.Field(i)
		if typ.Field(i).Type != reflect.TypeOf(Style{}) {
			continue
		}
		style := field.Interface().(Style)
		if !strings.HasPrefix(style.Prefix(), Reset()) {
			t.Errorf("%s prefix does not start with reset: %q", typ.Field(i).Name, style.Prefix())
		}
		if !strings.Contains(style.Code(), "48;2;") || !strings.Contains(style.Code(), "38;2;") {
			t.Errorf("%s code %q does not paint both foreground and background", typ.Field(i).Name, style.Code())
		}
	}
}

func TestNewStylesNormalizesInvalidAndMissingPalette(t *testing.T) {
	styles := NewStyles(Palette{Name: "", Background: "bogus"})
	if styles.Palette.Name != Default().Name {
		t.Fatalf("normalized name = %q, want %q", styles.Palette.Name, Default().Name)
	}
	if styles.Palette.Background != Default().Background {
		t.Fatalf("normalized background = %q, want %q", styles.Palette.Background, Default().Background)
	}
	if !strings.Contains(styles.Screen.Code(), "48;2;") || !strings.Contains(styles.Screen.Code(), "38;2;") {
		t.Fatalf("fallback styles missing colors: %q", styles.Screen.Code())
	}
}

func TestStyleRenderAndLine(t *testing.T) {
	styles := NewStyles(Light)
	rendered := styles.Error.Render("boom")
	if rendered != styles.Error.Prefix()+"boom"+Reset() {
		t.Fatalf("Render = %q", rendered)
	}
	if got := styles.Error.Renderf("%s %d", "boom", 2); !strings.Contains(got, "boom 2") {
		t.Fatalf("Renderf = %q", got)
	}
	if got := (Style{}).Render("plain"); got != "plain" {
		t.Fatalf("zero style Render = %q, want plain", got)
	}

	line := styles.Line("a" + styles.Error.Render("b") + "c")
	if !strings.HasPrefix(line, styles.Screen.Prefix()) {
		t.Fatalf("Line missing screen prefix: %q", line)
	}
	if !strings.HasSuffix(line, Reset()) {
		t.Fatalf("Line missing reset suffix: %q", line)
	}
	// Every reset inside the line must be followed by explicit screen colors.
	rest := line[len(styles.Screen.Prefix()):]
	for {
		index := strings.Index(rest, Reset())
		if index < 0 {
			break
		}
		after := rest[index+len(Reset()):]
		if after != "" && !strings.HasPrefix(after, styles.Screen.Code()) {
			t.Fatalf("reset inside line not followed by screen colors: %q", rest)
		}
		rest = after
	}
}

func TestPaintPadsTruncatesAndKeepsColors(t *testing.T) {
	styles := NewStyles(testPalette())
	padded := styles.Paint("hi", 5)
	if got := visibleWidth(padded); got != 5 {
		t.Fatalf("padded visible width = %d, want 5", got)
	}
	if !strings.HasSuffix(strings.TrimSuffix(padded, Reset()), "hi   ") {
		t.Fatalf("padded content = %q, want hi plus spaces", padded)
	}
	if !strings.Contains(padded, styles.Screen.Code()) {
		t.Fatalf("padded line lacks palette colors: %q", padded)
	}

	colored := styles.Paint(styles.Error.Render("abcdef"), 3)
	if !strings.Contains(colored, "abc") || strings.Contains(colored, "def") {
		t.Fatalf("truncated colored line = %q, want only abc", colored)
	}
	if got := visibleWidth(colored); got != 3 {
		t.Fatalf("truncated width = %d, want 3", got)
	}
	if got := styles.Paint("abc", 0); got != "" {
		t.Fatalf("Paint width 0 = %q, want empty", got)
	}
	if got := styles.Paint("hé", 3); visibleWidth(got) != 3 {
		t.Fatalf("unicode width = %d, want 3", visibleWidth(got))
	}
	if utf8.RuneCountInString("hé") != 2 {
		t.Fatal("test assumption broken")
	}
}

func TestMarkerClassification(t *testing.T) {
	styles := NewStyles(Light)

	cases := []struct {
		code string
		want MarkerKind
		ok   bool
	}{
		{styles.Link.code, MarkerLink, true},
		{styles.LinkHighlight.code, MarkerLink, true},
		{styles.TagLink.code, MarkerTag, true},
		{styles.TagHighlight.code, MarkerTag, true},
		{styles.FileLink.code, MarkerFile, true},
		{styles.FileHighlight.code, MarkerFile, true},
		{styles.Strong.code, MarkerNormal, true},
		{styles.AccentBold.code, MarkerNormal, true},
		{styles.SuccessBold.code, MarkerNormal, true},
		{styles.ErrorBold.code, MarkerNormal, true},
		{styles.WarningBold.code, MarkerNormal, true},
		{styles.DetailHighlight.code, MarkerNormal, true},
		{styles.Screen.code, 0, false},
		{styles.SearchMatch.code, 0, false},
		{"\x1b[34;4m", MarkerLink, true},
		{"\x1b[33;4m", MarkerTag, true},
		{"\x1b[32;4m", MarkerFile, true},
		{"\x1b[1;36m", MarkerNormal, true},
		{"\x1b[1;37m", MarkerNormal, true},
		{"\x1b[43m", 0, false},
		{"\x1b[7m", 0, false},
		{"\x1b[1;36;4m", 0, false},
		{"\x1b[0m", 0, false},
		{"plain", 0, false},
	}
	for _, tc := range cases {
		got, ok := styles.MarkerKind(tc.code)
		if ok != tc.ok || got != tc.want {
			t.Errorf("MarkerKind(%q) = %v, %v; want %v, %v", tc.code, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMarkersLocateDetailsAndSkipNonMarkers(t *testing.T) {
	styles := NewStyles(testPalette())
	line := "ID: " + styles.AccentBold.Render("20260101-000001") +
		" Link " + styles.Link.Render("TASK(20260101-000001)") +
		" " + styles.Screen.Render("plain") + " " + styles.SearchMatch.Render("hit")

	markers := styles.Markers(line)
	if len(markers) != 2 {
		t.Fatalf("Markers = %+v, want 2 detail markers", markers)
	}
	if markers[0].Kind != MarkerNormal {
		t.Errorf("first marker kind = %v, want normal", markers[0].Kind)
	}
	if markers[1].Kind != MarkerLink {
		t.Errorf("second marker kind = %v, want link", markers[1].Kind)
	}
	if line[markers[0].Start:markers[0].End] != styles.AccentBold.code {
		t.Errorf("first marker code = %q", line[markers[0].Start:markers[0].End])
	}
}

func TestHighlightSearchRestoresEnclosingStyle(t *testing.T) {
	styles := NewStyles(Dark)
	re := regexp.MustCompile(`(?i)alpha`)
	line := styles.Success.Render("Alpha beta alpha") + " alpha"

	got := styles.HighlightSearch(line, re)
	if strings.Count(got, styles.SearchMatch.Prefix()) != 3 {
		t.Fatalf("highlight count = %d, want 3:\n%q", strings.Count(got, styles.SearchMatch.Prefix()), got)
	}
	if !strings.Contains(got, styles.SearchMatch.Prefix()+"Alpha"+Reset()+styles.Success.code) {
		t.Fatalf("highlight did not restore enclosing style:\n%q", got)
	}
	if !strings.Contains(got, styles.SearchMatch.Prefix()+"alpha"+Reset()) {
		t.Fatalf("highlight did not restore unstyled text:\n%q", got)
	}

	// Query text that equals an escape sequence fragment must not match inside ANSI codes.
	ansiQuery := regexp.MustCompile(`38;2`)
	if got := styles.HighlightSearch(line, ansiQuery); got != line {
		t.Fatalf("ANSI query changed line:\n%q", got)
	}
	if got := styles.HighlightSearch(line, nil); got != line {
		t.Fatalf("nil regex changed line:\n%q", got)
	}
	empty := regexp.MustCompile(`^`)
	if got := styles.HighlightSearch(line, empty); got != line {
		t.Fatalf("empty match changed line:\n%q", got)
	}
}
