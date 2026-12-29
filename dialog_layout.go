package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mygo's Dialog caps the panel at 560 DIPs and gives it 20 DIPs of padding
// and a 1 DIP border on each side; s.Width on the panel is its outer width.
const dialogChrome = 42
const dialogMaxWidth = 560

func dialogColumn(panel ui.Element, contentWidth, gap float32) ui.Element {
	panel.Style(s.Width(min(contentWidth+dialogChrome, dialogMaxWidth)), s.MaxWidth(s.Fill))
	return ui.Column().Style(s.Gap(gap), s.Width(s.Fill), s.MinWidth(0))
}
