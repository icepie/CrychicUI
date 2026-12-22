package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BadgeVariant is a Badge's semantic color.
type BadgeVariant int

// Badge variants.
const (
	BadgeNeutral BadgeVariant = iota
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

// BadgeOptions tune a Badge.
type BadgeOptions struct {
	// Variant chooses the badge color.
	Variant BadgeVariant
}

// Badge is a small semantic pill.
func Badge[V ui.StringValue](text V, o BadgeOptions) ui.Element {
	if o.Variant < BadgeNeutral || o.Variant > BadgeDanger {
		panic("display: Badge variant out of range")
	}
	bg, fg, border := s.Palette.Surface, s.Palette.Text, s.Palette.Border
	switch o.Variant {
	case BadgeAccent:
		bg, fg, border = s.Palette.Accent, s.Palette.AccentText, s.Palette.Accent
	case BadgeSuccess:
		bg, fg, border = s.Palette.Success, s.Palette.AccentText, s.Palette.Success
	case BadgeWarning:
		bg, fg, border = s.Palette.Warning, s.Palette.AccentText, s.Palette.Warning
	case BadgeDanger:
		bg, fg, border = s.Palette.Danger, s.Palette.AccentText, s.Palette.Danger
	}
	return ui.Row().Style(
		s.AlignSelf(s.Center),
		s.Shrink(0),
		s.Padding(2, 8),
		s.Radius(999),
		s.Background(bg),
		s.TextColor(fg),
		s.BorderWidth(1),
		s.BorderColor(border),
	).Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
	})
}
