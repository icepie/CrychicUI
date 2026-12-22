package overlay

import (
	"fmt"
	"strings"

	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectMenuOptions tune a SelectMenu.
type SelectMenuOptions struct {
	// Placeholder shows while nothing is chosen; Empty when nothing matches.
	Placeholder, Search, Empty string
}

// SelectMenu is a button opening a searchable popover list of choices.
func SelectMenu(label string, options []string, chosen *ui.Signal[int], open *ui.Signal[bool], o SelectMenuOptions) ui.Element {
	if label == "" || len(options) == 0 || chosen == nil || open == nil {
		panic(fmt.Sprintf("overlay: SelectMenu %q needs options, chosen signal, and open signal", label))
	}
	if o.Placeholder == "" {
		o.Placeholder = "Select"
	}
	if o.Search == "" {
		o.Search = "Search"
	}
	if o.Empty == "" {
		o.Empty = "No matches"
	}

	query := ui.NewSignal("")
	ui.Watch(open.Get, func(now, prev bool) {
		if now && !prev {
			query.Set("")
			sound.Play(sound.Open)
		} else if !now && prev {
			sound.Play(sound.Close)
		}
	})

	root := ui.Box().Style(s.Width(s.Fill))
	root.Children(func() {
		trigger := kit.Press(
			ui.ButtonBase().Label(label).Expanded(open.Get).Style(
				s.Width(s.Fill),
				s.Height(36),
				s.Padding(0, 12),
				s.Gap(8),
				s.Radius(8),
				s.Align(s.Center),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Cursor(s.CursorPointer),
			),
		).OnClick(func() {
			open.Set(!open.Peek())
		})
		trigger.Children(func() {
			ui.Text(func() string {
				idx := chosen.Get()
				if idx < 0 || idx >= len(options) {
					return o.Placeholder
				}
				return options[idx]
			}).Style(
				s.Grow(1),
				s.SingleLine(true),
				s.FontSize(13),
				s.TextColor(func() s.Color {
					idx := chosen.Get()
					if idx < 0 || idx >= len(options) {
						return s.Palette.TextMuted
					}
					return s.Palette.Text
				}),
			)
			ui.Icon(icon.Must("chevrons-up-down")).Style(
				s.Width(15),
				s.Height(15),
				s.Shrink(0),
				s.TextColor(s.Palette.TextMuted),
			)
		})

		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(
				kit.Enter,
				s.Margin(4, 0, 0, 0),
				s.Width(280),
				s.Padding(6),
				s.Gap(6),
				s.Radius(10),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.18)}),
			)
			ui.TextInput(query).Label(o.Search).Placeholder(o.Search).AutoFocus().Style(
				s.Width(s.Fill),
				s.Height(32),
				s.Padding(0, 10),
				s.Radius(6),
				s.FontSize(12),
			)
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(220), s.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					q := strings.TrimSpace(query.Get())
					cur := chosen.Get()
					matched := 0
					for idx, opt := range options {
						if q != "" {
							lo, _ := kit.IndexFold(opt, q)
							if lo < 0 {
								continue
							}
						}
						matched++
						i := idx
						isSel := i == cur
						row := ui.ButtonBase().Label(opt).Style(
							s.Width(s.Fill),
							s.Padding(6, 10),
							s.Gap(8),
							s.Radius(6),
							s.Align(s.Center),
							s.Background(s.Transparent),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.When(isSel, s.Background(s.Palette.Accent.Alpha(0.14))),
							s.Cursor(s.CursorPointer),
						).OnClick(func() {
							chosen.Set(i)
							open.Set(false)
							sound.Play(sound.Select)
							kit.Log("SelectMenu", "chose", "index", i)
						})
						row.Children(func() {
							ui.Text(opt).Style(
								s.Grow(1),
								s.FontSize(12),
								s.SingleLine(true),
								s.TextColor(s.Palette.Text),
								s.When(isSel, s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent)),
							)
							if isSel {
								ui.Icon(icon.Must("check")).Style(
									s.Width(14),
									s.Height(14),
									s.Shrink(0),
									s.TextColor(s.Palette.Accent),
								)
							}
						})
					}
					if matched == 0 {
						ui.Box().Style(s.Width(s.Fill), s.Padding(12, 8), s.Align(s.Center)).Children(func() {
							kit.Muted(o.Empty).Style(s.FontSize(12))
						})
					}
				})
			})
		})
	})
	return root
}
