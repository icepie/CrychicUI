package form

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// HelpPopover is a "?" button opening help in a popover.
func HelpPopover(label, help string) ui.Element {
	c := ui.Current()
	if label == "" || help == "" {
		panic("form: HelpPopover needs a label and help")
	}
	t := c.Theme()
	open := ui.NewSignal(false)
	b := kit.Press(ui.ButtonBase().Label(label).Style(
		s.Width(t.Space(6)),
		s.Height(t.Space(6)),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(999),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
		s.TextColor(func() s.Color {
			if open.Get() {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted
		}),
		s.Hover(s.TextColor(s.Palette.Accent)),
	)).Expanded(open.Get).Children(func() {
		ui.Icon(icon.Must("circle-question-mark")).Style(s.Width(16), s.Height(16))
	})
	b.OnClick(func() {
		next := !open.Get()
		open.Set(next)
		if next {
			sound.Play(sound.Open)
			kit.Log("HelpPopover", "open")
		}
	})
	ui.Popover(b, open, func(ui.Element) {
		ui.Text(help).Style(s.MaxWidth(t.Rem(18)))
	})
	return b
}
