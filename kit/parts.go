package kit

import (
	"github.com/icepie/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardHead is a card's title row: icon, title, then trailing.
func CardHead(glyph, title string, trailing func()) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Gap(8),
		s.Align(s.Center),
		s.Padding(10, 12),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(14), s.Height(14), s.Shrink(0), s.TextColor(s.Palette.TextMuted))
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		if trailing != nil {
			trailing()
		}
	})
}

// Chip is a small tinted pill; new text cross-fades.
func Chip[V ui.StringValue](text V, ink s.Color) ui.Element {
	return ui.Row().Style(
		s.Shrink(0),
		s.Padding(2, 8),
		s.Radius(999),
		s.Background(ink.Alpha(0.12)),
	).Children(func() {
		ui.Text(text).Style(
			s.FontSize(11),
			s.FontWeight(s.Bold),
			s.TextColor(ink),
			s.Shrink(0),
		).ContentTransition(ui.ContentTransition{})
	})
}
