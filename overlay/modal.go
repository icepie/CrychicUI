package overlay

import (
	"fmt"

	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalOptions tune a Modal.
type ModalOptions struct {
	// Close names the close button.
	Close string
	// Width sets the dialog width in DIPs; zero defaults to 440.
	Width float32
}

// Modal is a titled dialog rendered over a dimmed backdrop via MyGo 1.0 ui.Dialog.
func Modal[V ui.StringValue](title V, open *ui.Signal[bool], o ModalOptions, content func()) {
	if open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Modal needs open signal and content"))
	}
	if o.Close == "" {
		o.Close = "Close"
	}
	width := o.Width
	if width <= 0 {
		width = 440
	}
	ui.Watch(open.Get, func(now, prev bool) {
		if now && !prev {
			sound.Play(sound.Open)
		} else if !now && prev {
			sound.Play(sound.Close)
		}
	})
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(
			kit.Pop,
			s.Width(width),
			s.MaxWidth(s.Percent(92)),
			s.Padding(20),
			s.Gap(14),
			s.Radius(12),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Color: kit.Shade(0.24)}),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(16),
				s.FontWeight(s.Bold),
				s.TextColor(s.Palette.Text),
				s.Grow(1),
			)
			ui.ButtonBase().Label(o.Close).Style(
				s.Width(28),
				s.Height(28),
				s.Radius(6),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(s.Transparent),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Pressed(s.Background(s.Palette.SurfacePressed)),
				s.Cursor(s.CursorPointer),
			).OnClick(func() {
				open.Set(false)
			}).Children(func() {
				ui.Icon(icon.Must("x")).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
			})
		})
		content()
	})
}
