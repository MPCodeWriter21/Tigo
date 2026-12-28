package theme

import "github.com/MPCodeWriter21/Tigo/internal/gocui"

// ClassicViewColors returns the terminal ANSI attributes used by the original
// Tigo 1.0/1.1 scheme for normal views.
func (p Palette) ClassicViewColors() (fg, bg, selFg, selBg, frame, title gocui.Attribute, ok bool) {
	if !p.Classic() {
		return 0, 0, 0, 0, 0, 0, false
	}
	return gocui.ColorWhite, gocui.ColorDefault, gocui.ColorDefault, gocui.ColorCyan,
		gocui.ColorWhite, gocui.ColorWhite, true
}

// ClassicStatusBarColors returns the original status bar colors.
func (p Palette) ClassicStatusBarColors() (fg, bg gocui.Attribute, ok bool) {
	if !p.Classic() {
		return 0, 0, false
	}
	return gocui.ColorBlue, gocui.ColorBlack, true
}

// ClassicCurrentFrameColor returns the original active-view frame color.
func (p Palette) ClassicCurrentFrameColor() (gocui.Attribute, bool) {
	if !p.Classic() {
		return 0, false
	}
	return gocui.ColorGreen, true
}
