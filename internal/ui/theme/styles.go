package theme

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Reset returns the SGR sequence that restores terminal defaults.
func Reset() string { return "\x1b[0m" }

var sgrTokenRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// Style is a palette-derived terminal style. Prefix includes the reset and
// explicit foreground/background colors, so every rendered segment paints
// both colors even on a terminal with a different default background.
type Style struct {
	prefix string
	code   string
}

// Prefix returns the escape sequence that starts the style.
func (s Style) Prefix() string { return s.prefix }

// Code returns the style's SGR sequence without the leading reset.
func (s Style) Code() string { return s.code }

// Suffix returns the escape sequence that ends the style.
func (s Style) Suffix() string { return Reset() }

// Render wraps text in the style.
func (s Style) Render(text string) string {
	if s.prefix == "" {
		return text
	}
	return s.prefix + text + Reset()
}

// Renderf formats and wraps text in the style.
func (s Style) Renderf(format string, a ...any) string {
	return s.Render(fmt.Sprintf(format, a...))
}

// MarkerKind classifies an ANSI code that marks a copyable detail or
// hyperlink in the details view.
type MarkerKind int

const (
	MarkerNormal MarkerKind = iota
	MarkerLink
	MarkerTag
	MarkerFile
)

// Styles are the prebuilt styles derived from one Palette.
type Styles struct {
	Palette Palette

	// Shared style names, useful to keep rendering code on palette tokens.
	Screen           Style
	Header           Style
	HeaderPath       Style
	TabActive        Style
	TabIdle          Style
	Separator        Style
	Content          Style
	Footer           Style
	FooterKey        Style
	Title            Style
	Body             Style
	Muted            Style
	Accent           Style
	Bullet           Style
	Error            Style
	Success          Style
	Warning          Style
	Priority         Style
	StatusOpen       Style
	StatusOpenBold   Style
	StatusClosed     Style
	StatusClosedBold Style
	StatusCustom     Style
	StatusCustomBold Style
	HelpKey          Style
	HelpDesc         Style
	RowCursor        Style
	RowSelected      Style
	Popup            Style

	// Attribute and semantic variants used by Tigo's views.
	Strong          Style
	MutedBold       Style
	AccentBold      Style
	ErrorBold       Style
	SuccessBold     Style
	WarningBold     Style
	Border          Style
	Selection       Style
	Selected        Style
	SelectedAccent  Style
	SelectedError   Style
	SelectedMuted   Style
	Link            Style
	TagLink         Style
	FileLink        Style
	DetailHighlight Style
	LinkHighlight   Style
	TagHighlight    Style
	FileHighlight   Style
	SearchMatch     Style
}

func fallbackColor(value, fallback Color) Color {
	if _, _, _, err := value.RGB(); err != nil {
		return fallback
	}
	return value
}

func normalizePalette(palette Palette) Palette {
	if palette.Name == "" {
		palette.Name = Default().Name
	}
	if palette.variant == "" && palette.Name == Default().Name {
		palette.variant = Default().variant
	}
	palette.Background = fallbackColor(palette.Background, Default().Background)
	palette.Foreground = fallbackColor(palette.Foreground, Default().Foreground)
	palette.Accent = fallbackColor(palette.Accent, Default().Accent)
	palette.Muted = fallbackColor(palette.Muted, Default().Muted)
	palette.Border = fallbackColor(palette.Border, Default().Border)
	palette.Selection = fallbackColor(palette.Selection, Default().Selection)
	palette.Selected = fallbackColor(palette.Selected, Default().Selected)
	palette.Error = fallbackColor(palette.Error, Default().Error)
	palette.Success = fallbackColor(palette.Success, Default().Success)
	palette.Warning = fallbackColor(palette.Warning, Default().Warning)
	return palette
}

func makeStyle(fg, bg Color, bold, underline, reverse bool) Style {
	fr, fgG, fb, _ := fg.RGB()
	br, bgG, bb, _ := bg.RGB()
	var code strings.Builder
	fmt.Fprintf(&code, "\x1b[48;2;%d;%d;%d;38;2;%d;%d;%d", br, bgG, bb, fr, fgG, fb)
	if bold {
		code.WriteString(";1")
	}
	if underline {
		code.WriteString(";4")
	}
	if reverse {
		code.WriteString(";7")
	}
	code.WriteString("m")
	sgr := code.String()
	return Style{prefix: Reset() + sgr, code: sgr}
}

func makeLegacyStyle(code string) Style {
	return Style{prefix: Reset() + code, code: code}
}

// classicStyles reproduces the original Tigo 1.0/1.1 ANSI color palette and
// semantic color mapping while keeping the palette-derived structure.
func classicStyles(palette Palette) Styles {
	screen := makeLegacyStyle("\x1b[39;49m")
	defaultFg := makeLegacyStyle("\x1b[39m")
	white := makeLegacyStyle("\x1b[37m")
	whiteBold := makeLegacyStyle("\x1b[1;37m")
	cyan := makeLegacyStyle("\x1b[36m")
	cyanBold := makeLegacyStyle("\x1b[1;36m")
	green := makeLegacyStyle("\x1b[32m")
	greenBold := makeLegacyStyle("\x1b[1;32m")
	yellow := makeLegacyStyle("\x1b[33m")
	yellowBold := makeLegacyStyle("\x1b[1;33m")
	blue := makeLegacyStyle("\x1b[34m")
	blueBold := makeLegacyStyle("\x1b[1;34m")
	magenta := makeLegacyStyle("\x1b[35m")
	magentaBold := makeLegacyStyle("\x1b[1;35m")
	red := makeLegacyStyle("\x1b[31m")
	redBold := makeLegacyStyle("\x1b[1;31m")
	selected := makeLegacyStyle("\x1b[30;46m")
	selectedBold := makeLegacyStyle("\x1b[1;30;46m")
	selectedError := makeLegacyStyle("\x1b[31;46m")
	link := makeLegacyStyle("\x1b[34;4m")
	tagLink := makeLegacyStyle("\x1b[33;4m")
	fileLink := makeLegacyStyle("\x1b[32;4m")
	linkHighlight := makeLegacyStyle("\x1b[44;37;4m")
	tagHighlight := makeLegacyStyle("\x1b[44;33;4m")
	fileHighlight := makeLegacyStyle("\x1b[44;32;4m")
	return Styles{
		Palette:          palette,
		Screen:           screen,
		Header:           cyanBold,
		HeaderPath:       white,
		TabActive:        selectedBold,
		TabIdle:          white,
		Separator:        white,
		Content:          screen,
		Footer:           blue,
		FooterKey:        cyan,
		Title:            cyanBold,
		Body:             screen,
		Muted:            white,
		Accent:           cyan,
		Bullet:           cyan,
		Error:            red,
		Success:          green,
		Warning:          yellow,
		Priority:         blueBold,
		StatusOpen:       white,
		StatusOpenBold:   whiteBold,
		StatusClosed:     green,
		StatusClosedBold: greenBold,
		StatusCustom:     magenta,
		StatusCustomBold: magentaBold,
		HelpKey:          cyanBold,
		HelpDesc:         defaultFg,
		RowCursor:        selected,
		RowSelected:      selected,
		Popup:            screen,
		Strong:           whiteBold,
		MutedBold:        whiteBold,
		AccentBold:       cyanBold,
		ErrorBold:        redBold,
		SuccessBold:      greenBold,
		WarningBold:      yellowBold,
		Border:           white,
		Selection:        selected,
		Selected:         selected,
		SelectedAccent:   selectedBold,
		SelectedError:    selectedError,
		SelectedMuted:    selected,
		Link:             link,
		TagLink:          tagLink,
		FileLink:         fileLink,
		DetailHighlight:  makeLegacyStyle("\x1b[46;30m"),
		LinkHighlight:    linkHighlight,
		TagHighlight:     tagHighlight,
		FileHighlight:    fileHighlight,
		SearchMatch:      makeLegacyStyle("\x1b[43m"),
	}
}

// NewStyles builds every style used by the UI from one palette.
func NewStyles(palette Palette) Styles {
	palette = normalizePalette(palette)
	if palette.Classic() {
		return classicStyles(palette)
	}
	fg := palette.Foreground
	bg := palette.Background
	style := func(f, b Color, bold, underline bool) Style {
		return makeStyle(f, b, bold, underline, false)
	}
	body := style(fg, bg, false, false)
	return Styles{
		Palette:          palette,
		Screen:           body,
		Header:           style(palette.Accent, bg, true, false),
		HeaderPath:       style(palette.Muted, bg, false, false),
		TabActive:        style(palette.Background, palette.Accent, true, false),
		TabIdle:          style(palette.Muted, bg, false, false),
		Separator:        style(palette.Border, bg, false, false),
		Content:          body,
		Footer:           style(palette.Muted, bg, false, false),
		FooterKey:        style(palette.Accent, bg, false, false),
		Title:            style(palette.Accent, bg, true, false),
		Body:             body,
		Muted:            style(palette.Muted, bg, false, false),
		Accent:           style(palette.Accent, bg, false, false),
		Bullet:           style(palette.Accent, bg, false, false),
		Error:            style(palette.Error, bg, false, false),
		Success:          style(palette.Success, bg, false, false),
		Warning:          style(palette.Warning, bg, false, false),
		Priority:         style(palette.Accent, bg, true, false),
		StatusOpen:       style(palette.Warning, bg, false, false),
		StatusOpenBold:   style(palette.Warning, bg, true, false),
		StatusClosed:     style(palette.Success, bg, false, false),
		StatusClosedBold: style(palette.Success, bg, true, false),
		StatusCustom:     style(palette.Accent, bg, false, false),
		StatusCustomBold: style(palette.Accent, bg, true, false),
		HelpKey:          style(palette.Accent, bg, true, false),
		HelpDesc:         body,
		RowCursor:        style(fg, palette.Selection, false, false),
		RowSelected:      style(fg, palette.Selected, false, false),
		Popup:            style(fg, bg, false, false),
		Strong:           style(fg, bg, true, false),
		MutedBold:        style(palette.Muted, bg, true, false),
		AccentBold:       style(palette.Accent, bg, true, false),
		ErrorBold:        style(palette.Error, bg, true, false),
		SuccessBold:      style(palette.Success, bg, true, false),
		WarningBold:      style(palette.Warning, bg, true, false),
		Border:           style(palette.Border, bg, false, false),
		Selection:        style(fg, palette.Selection, false, false),
		Selected:         style(fg, palette.Selected, false, false),
		SelectedAccent:   style(palette.Accent, palette.Selected, true, false),
		SelectedError:    style(palette.Error, palette.Selected, false, false),
		SelectedMuted:    style(palette.Muted, palette.Selected, false, false),
		Link:             style(palette.Accent, bg, false, true),
		TagLink:          style(palette.Warning, bg, false, true),
		FileLink:         style(palette.Success, bg, false, true),
		DetailHighlight:  style(fg, palette.Selection, true, false),
		LinkHighlight:    style(palette.Accent, palette.Selection, true, true),
		TagHighlight:     style(palette.Warning, palette.Selection, false, true),
		FileHighlight:    style(palette.Success, palette.Selection, false, true),
		SearchMatch:      style(palette.Background, palette.Warning, true, false),
	}
}

// MarkerKind classifies an ANSI SGR code emitted for a detail field or
// hyperlink. It recognizes the active theme's styles and legacy basic-color
// markers so details remain copyable and followable after the palette switch.
func (s Styles) MarkerKind(code string) (MarkerKind, bool) {
	if code == "" || code == s.SearchMatch.code || code == s.Screen.code {
		return 0, false
	}
	switch code {
	case s.Link.code, s.LinkHighlight.code:
		return MarkerLink, true
	case s.TagLink.code, s.TagHighlight.code:
		return MarkerTag, true
	case s.FileLink.code, s.FileHighlight.code:
		return MarkerFile, true
	case s.Strong.code, s.MutedBold.code, s.AccentBold.code, s.SuccessBold.code,
		s.ErrorBold.code, s.WarningBold.code, s.DetailHighlight.code,
		s.Muted.code, s.Accent.code, s.Success.code, s.Error.code, s.Warning.code:
		return MarkerNormal, true
	}
	return legacyMarkerKind(code)
}

func legacyMarkerKind(code string) (MarkerKind, bool) {
	if len(code) < 5 || !strings.HasPrefix(code, "\x1b[") || !strings.HasSuffix(code, "m") {
		return 0, false
	}
	params := strings.Split(code[2:len(code)-1], ";")
	if len(params) == 0 || len(params) > 2 {
		return 0, false
	}
	var bold, underline bool
	var fg string
	for _, param := range params {
		switch param {
		case "1":
			bold = true
		case "4":
			underline = true
		case "32":
			if fg == "" {
				fg = "green"
			}
		case "33":
			if fg == "" {
				fg = "yellow"
			}
		case "34":
			if fg == "" {
				fg = "blue"
			}
		}
	}
	if underline {
		switch fg {
		case "yellow":
			return MarkerTag, true
		case "green":
			return MarkerFile, true
		default:
			return MarkerLink, true
		}
	}
	if bold {
		return MarkerNormal, true
	}
	return 0, false
}

// DetailMarker locates one marker escape sequence in a detail line.
type DetailMarker struct {
	Start int
	End   int
	Kind  MarkerKind
}

// Markers returns the detail and hyperlink markers embedded in line.
func (s Styles) Markers(line string) []DetailMarker {
	var markers []DetailMarker
	for _, loc := range sgrTokenRegex.FindAllStringIndex(line, -1) {
		code := line[loc[0]:loc[1]]
		if kind, ok := s.MarkerKind(code); ok {
			markers = append(markers, DetailMarker{Start: loc[0], End: loc[1], Kind: kind})
		}
	}
	return markers
}

// HighlightSearch wraps visible matches of re in the search match style while
// restoring the enclosing style after each match. Matches never span escape
// codes because each visible segment is searched on its own.
func (s Styles) HighlightSearch(line string, re *regexp.Regexp) string {
	if re == nil || line == "" {
		return line
	}
	var out strings.Builder
	last := 0
	active := ""
	for _, loc := range sgrTokenRegex.FindAllStringIndex(line, -1) {
		out.WriteString(s.highlightSegment(line[last:loc[0]], re, active))
		token := line[loc[0]:loc[1]]
		out.WriteString(token)
		switch token {
		case Reset():
			active = ""
		default:
			active = token
		}
		last = loc[1]
	}
	out.WriteString(s.highlightSegment(line[last:], re, active))
	return out.String()
}

func (s Styles) highlightSegment(segment string, re *regexp.Regexp, active string) string {
	if segment == "" || s.SearchMatch.code == "" {
		return segment
	}
	matches := re.FindAllStringIndex(segment, -1)
	if len(matches) == 0 {
		return segment
	}
	var out strings.Builder
	cursor := 0
	for _, match := range matches {
		if match[0] < cursor || match[1] == match[0] {
			continue
		}
		out.WriteString(segment[cursor:match[0]])
		out.WriteString(s.SearchMatch.prefix)
		out.WriteString(segment[match[0]:match[1]])
		out.WriteString(Reset())
		if active != "" {
			out.WriteString(active)
		}
		cursor = match[1]
	}
	out.WriteString(segment[cursor:])
	return out.String()
}

// BaseStyle returns an unstyled body segment that still paints both palette
// colors. Rendering an empty string with it restores the screen colors.
func (s Styles) BaseStyle() Style { return s.Screen }

// Line wraps a rendered line with the palette background and foreground. It
// does not pad or truncate, so wrapped text keeps all of its characters. Every
// reset inside the line is followed by the screen colors, so nested styles and
// resets never leave a cell on the terminal default colors.
func (s Styles) Line(line string) string {
	if s.Screen.code == "" {
		return line
	}
	line = strings.ReplaceAll(line, Reset(), Reset()+s.Screen.code)
	return s.Screen.prefix + line + Reset()
}

// Paint truncates or pads line to width, then paints the palette background
// and foreground across nested style resets.
func (s Styles) Paint(line string, width int) string {
	if width <= 0 {
		return ""
	}
	line = truncateVisible(line, width)
	if pad := width - visibleWidth(line); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	return s.Line(line)
}

func visibleWidth(line string) int {
	width := 0
	for i := 0; i < len(line); {
		if strings.HasPrefix(line[i:], "\x1b[") {
			if end := strings.IndexByte(line[i:], 'm'); end >= 0 {
				i += end + 1
				continue
			}
		}
		_, size := utf8.DecodeRuneInString(line[i:])
		i += size
		width++
	}
	return width
}

func truncateVisible(line string, width int) string {
	if width <= 0 {
		return ""
	}
	count := 0
	for i := 0; i < len(line); {
		if strings.HasPrefix(line[i:], "\x1b[") {
			if end := strings.IndexByte(line[i:], 'm'); end >= 0 {
				i += end + 1
				continue
			}
		}
		_, size := utf8.DecodeRuneInString(line[i:])
		if count == width {
			return line[:i]
		}
		count++
		i += size
	}
	return line
}
