package navigation

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// PillTabs are tabs whose pill slides to the chosen one.
func PillTabs(label string, names []string, active *int) ui.Element {
	c := ui.Current()
	tabs("PillTabs", label, names, active)
	t := c.Theme()
	sig := ui.NewSignal(*active)
	parts := ui.TabsBase(sig)
	root := parts.List.Label(label).Style(
		s.AlignSelf(s.Start),
		s.Gap(t.Space(0.5)),
		s.Padding(t.Space(0.5)),
		s.Radius(999),
		s.Background(s.Palette.Surface),
	)
	root.Children(func() {
		for i, name := range names {
			idx := i
			tab := parts.Tab().Key(idx).Style(
				s.Radius(999),
				ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
				s.TextColor(func() s.Color {
					if sig.Get() == idx {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
				s.Hover(s.TextColor(s.Palette.Text)),
			)
			tab.Children(func() {
				stack(func() bool { return sig.Get() == idx }, func() ui.Element {
					return ui.Box().Style(
						s.Radius(999),
						s.Background(s.Palette.Background),
						s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: kit.Shade(0.12)}),
						kit.Enter,
					)
				}, func() ui.Element {
					return ui.Box().Style(s.Padding(t.Space(1.5), t.Space(4))).Children(func() {
						ui.Text(name).Style(s.SingleLine(true))
					})
				})
			})
		}
	})
	root.OnChange(func() {
		*active = sig.Get()
		sound.Play(sound.Select)
		kit.Log("PillTabs", "picked", "index", *active)
	})
	return root
}
