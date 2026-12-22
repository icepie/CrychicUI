package choice

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// SearchDropdownOptions tune a SearchDropdown.
type SearchDropdownOptions struct {
	// Placeholder fills the empty filter; "Search" when empty.
	Placeholder string
	// Empty shows when nothing matches; "No results" when empty.
	Empty string
}

// SearchDropdown is a select whose popup filters as you type.
func SearchDropdown(label string, options []string, selected *string, o SearchDropdownOptions) ui.Element {
	c := ui.Current()
	distinct(who("SearchDropdown", label), options)
	if label == "" || selected == nil || !slices.Contains(options, *selected) {
		panic("choice: " + who("SearchDropdown", label) + " needs a label and a valid selection")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	if o.Empty == "" {
		o.Empty = "No results"
	}
	t := c.Theme()
	open := ui.NewSignal(false)
	query := ui.NewSignal("")
	selSig := ui.NewSignal(*selected)
	root := ui.ButtonBase().Label(label)
	root.OnClick(func() {
		next := !open.Get()
		open.Set(next)
		query.Set("")
	})
	trigger(root, open.Get, func() { ui.Text(selSig.Get).Style(s.SingleLine(true)) })

	pick := func(chosen string) {
		open.Set(false)
		sound.Play(sound.Select)
		if chosen != *selected {
			*selected = chosen
			selSig.Set(chosen)
			root.SetChanged()
			kit.Log("SearchDropdown", "selected", "index", slices.Index(options, chosen))
		}
	}

	filterMatches := func() []string {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var matches []string
		for _, option := range options {
			if strings.Contains(strings.ToLower(option), q) {
				matches = append(matches, option)
			}
		}
		return matches
	}

	ui.PopoverBase(root, open, func(p ui.Element) {
		panel(p).Style(s.MinWidth(func() float32 { return root.LayoutBounds().W }), s.Gap(t.Space(1)))
		ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("search")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			in := ui.TextInputBase(query)
			in.OnSubmit(func() {
				if matches := filterMatches(); len(matches) > 0 {
					pick(matches[0])
				}
			})
			in.Key("filter").Placeholder(o.Placeholder).Style(s.Grow(1)).Label(o.Placeholder).AutoFocus()
		})
		optionList(func() {
			ui.Show(func() bool { return len(filterMatches()) == 0 }, func() {
				kit.Muted(o.Empty).Style(s.Padding(t.Space(1.5), t.Space(2.5)), kit.Enter)
			})
			ui.For(filterMatches, func(v string) string { return v }, func(option string) {
				item := ui.ButtonBase().Key(option).Label(option).Style(s.Justify(s.Start))
				entry(item, option, func() bool { return option == selSig.Get() }).Style(kit.Enter)
				item.OnClick(func() {
					pick(option)
				})
			})
		})
	})
	return root
}
