package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// link builds a text link with an animated underline.
func link(label, url string, external bool) ui.Element {
	c := ui.Current()
	if label == "" || url == "" {
		panic("typography: link needs a label and URL")
	}
	t := c.Theme()
	hovered := ui.NewSignal(false)
	hover := ui.AnimateTo(func() float32 {
		if hovered.Get() {
			return 1
		}
		return 0
	}, ui.Snappy)
	root := ui.ButtonBase().Role(ui.RoleLink).Style(
		s.AlignSelf(s.Start),
		s.Gap(t.Space(1)),
		s.TextColor(s.Palette.Accent),
	).OnHover(hovered.Set)
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if v := hover.Get(); v > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W * v, H: 1}, s.Palette.Accent, 0)
		}
	})
	root.Children(func() {
		ui.Text(label)
		if external {
			ui.Icon(icon.Must("arrow-up-right")).Style(
				s.Width(16),
				s.Height(16),
				s.X(func() float32 { return 2 * hover.Get() }),
			)
		}
	})
	kit.OnClick(root, sound.Tap, func() {
		c.OpenURL(url)
	})
	return root
}

// TextLink is a link whose underline grows on hover.
func TextLink(label, url string) ui.Element {
	return link(label, url, false)
}
