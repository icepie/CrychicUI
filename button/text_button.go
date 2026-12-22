package button

import (
	"github.com/icepie/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var textButtonStyle = s.Of(
	s.Padding(4, 6),
	s.Radius(6),
	s.Align(s.Center),
	s.Justify(s.Center),
	s.Background(s.Transparent),
	s.TextColor(s.Palette.Accent),
	s.Cursor(s.CursorPointer),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
	s.Hover(s.TextColor(s.Palette.AccentHover)),
	s.Pressed(s.TextColor(s.Palette.AccentPressed)),
)

// TextButton is an inline text action with animated hover/press color.
func TextButton[V ui.StringValue](label V) ui.Element {
	b := kit.Press(ui.ButtonBase().Label(label).Style(textButtonStyle))
	return b.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.NoWrap(true))
	})
}
