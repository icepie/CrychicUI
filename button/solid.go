package button

import (
	"github.com/icepie/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	baseButtonStyle = s.Of(
		s.Padding(0, 14),
		s.Height(36),
		s.Radius(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(6),
		s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
	)

	solidStyle = s.Of(
		baseButtonStyle,
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.FontWeight(s.Semibold),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
	)
)

// Solid is an accent button with animated hover and press states.
func Solid[V ui.StringValue](label V) ui.Element {
	b := kit.Press(ui.ButtonBase().Label(label).Style(solidStyle))
	return b.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.NoWrap(true))
	})
}
