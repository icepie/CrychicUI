package button

import (
	"github.com/icepie/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var outlineStyle = s.Of(
	baseButtonStyle,
	s.Background(s.Palette.Background),
	s.TextColor(s.Palette.Text),
	s.BorderWidth(1),
	s.BorderColor(s.Palette.Border),
	s.Hover(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover)),
	s.Pressed(s.BorderColor(s.Palette.AccentPressed), s.Background(s.Palette.SurfacePressed)),
)

// Outline is a bordered button with animated border and surface transitions.
func Outline[V ui.StringValue](label V) ui.Element {
	b := kit.Press(ui.ButtonBase().Label(label).Style(outlineStyle))
	return b.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.NoWrap(true))
	})
}
