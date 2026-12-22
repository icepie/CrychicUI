package feedback

import (
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToasterOptions tune a Toaster.
type ToasterOptions struct {
	// Close names each close button; "Close" when empty.
	Close string
	// Align places the toast stack horizontally; defaults to s.Center.
	Align s.Alignment
}

func toastAccent(kind string) (string, s.Color) {
	switch kind {
	case "success":
		return "check-circle-2", s.Palette.Success
	case "warning":
		return "alert-triangle", s.Palette.Warning
	case "error":
		return "alert-circle", s.Palette.Danger
	default:
		return "info", s.Palette.Accent
	}
}

// Toaster styles window toasts via MyGo 1.0's ToastViewportBase.
func Toaster(o ToasterOptions) {
	if o.Close == "" {
		o.Close = "Close"
	}
	align := o.Align
	if align == 0 {
		align = s.Center
	}
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(
			s.Position(s.Absolute),
			s.Bottom(16),
			s.Left(16),
			s.Right(16),
			s.Gap(8),
			s.Align(align),
		)
	}, func(t ui.ToastParts) {
		sound.Play(sound.Notify)
		glyph, tone := toastAccent(t.Type)
		t.Root.Style(
			kit.Enter,
			s.MinWidth(220),
			s.MaxWidth(420),
			s.Padding(10, 14),
			s.Gap(10),
			s.Radius(10),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: kit.Shade(0.18)}),
			s.Align(s.Center),
		)
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(16), s.Height(16), s.Shrink(0), s.TextColor(tone))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(t.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				if t.Description != "" {
					ui.Text(t.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
			})
			if t.Action != "" {
				t.ActionButton().Style(
					s.Padding(4, 10),
					s.Radius(6),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Background),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Children(func() {
					ui.Text(t.Action).Style(s.FontSize(12), s.SingleLine(true))
				})
			}
			t.CloseButton().Label(o.Close).Style(
				s.Width(24),
				s.Height(24),
				s.Radius(6),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Shrink(0),
				s.Background(s.Transparent),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Children(func() {
				ui.Icon(icon.Must("x")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}
