// Package content holds documentation and reading components.
package content

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
)

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size), style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	return surface().Style(kit.Enter)
}

// surface is a card that leaves arrival to its caller.
func surface() ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(t.Radius*1.5),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Background(style.Palette.Background),
		style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}),
	)
}
