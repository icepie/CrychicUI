package choice

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
)

var quick = ui.Animation{Duration: 120 * time.Millisecond}

// trigger styles a button that opens a popup below it.
func trigger(b ui.Element, open func() bool, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b.Style(
		s.Justify(s.SpaceBetween),
		s.MinWidth(t.Space(35)),
		s.Gap(t.Space(2)),
		s.Padding(t.Space(1.5), t.Space(3)),
		s.Radius(t.Radius),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		ui.Animate(&ui.Transition{Animation: quick, Colors: true}),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	turn := ui.AnimateTo(func() float32 { return 180 * unit(open()) }, ui.Snappy)
	return b.Children(func() {
		content()
		ui.Icon(icon.Must("chevron-down")).Style(
			s.Width(16),
			s.Height(16),
			s.TextColor(s.Palette.TextMuted),
			s.Rotate(turn.Get),
		)
	})
}

// panel styles a popup panel that scales in.
func panel(p ui.Element) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return p.Style(
		s.Margin(t.Space(1), 0, 0, 0),
		s.Padding(t.Space(1)),
		s.Radius(t.Radius+2),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.18)}),
		kit.Pop,
	)
}

// optionList bounds a popup's options and scrolls the rest.
func optionList(fn func()) ui.Element {
	c := ui.Current()
	return ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(c.Theme().Space(72))).Children(fn)
}

// entry styles a popup row whose check pops in.
func entry(item ui.Element, label string, chosen func() bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	item.Style(
		s.Gap(t.Space(2)),
		s.Padding(t.Space(1.5), t.Space(2.5)),
		s.Radius(t.Radius),
		ui.Animate(&ui.Transition{Animation: quick, Colors: true}),
		s.Background(s.Transparent),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
	)
	k := ui.AnimateTo(func() float32 { return unit(chosen()) }, ui.Bouncy)
	return item.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1))
		ui.Icon(icon.Must("check")).Style(
			s.Width(16),
			s.Height(16),
			s.Scale(k.Get),
			s.Opacity(func() float32 { return min(max(k.Get(), 0), 1) }),
		)
	})
}
