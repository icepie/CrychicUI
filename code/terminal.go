package code

import (
	"strings"

	"github.com/icepie/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TerminalOptions tune a Terminal.
type TerminalOptions struct {
	// Height of the view; zero gives the default (240 DIPs).
	Height float32
	Prompt string
}

// Terminal shows log or command output under a dark chrome title bar with auto-follow scroll.
func Terminal(label string, lines []string, o TerminalOptions) ui.Element {
	if label == "" {
		panic("code: Terminal needs a label")
	}
	if o.Prompt == "" {
		o.Prompt = "$"
	}
	height := o.Height
	if height <= 0 {
		height = 240
	}

	bg := s.Hex("#0d1117")
	chromeBg := s.Hex("#161b22")
	fg := s.Hex("#e6edf3")
	mutedFg := s.Hex("#8b949e")
	border := s.Hex("#30363d")

	root := ui.Column().Role(ui.RoleGroup).Label(label).Style(
		s.Width(s.Fill),
		s.Height(height),
		s.Radius(10),
		s.Overflow(s.Clip),
		s.Background(bg),
		s.TextColor(fg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: kit.Shade(0.14)}),
	)
	root.Children(func() {
		// Terminal title bar chrome
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(30),
			s.Padding(0, 12),
			s.Gap(6),
			s.Align(s.Center),
			s.Background(chromeBg),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(border),
			s.Shrink(0),
		).Children(func() {
			ui.Box().Style(s.Width(9), s.Height(9), s.Radius(999), s.Background(s.Hex("#ff5f56")))
			ui.Box().Style(s.Width(9), s.Height(9), s.Radius(999), s.Background(s.Hex("#ffbd2e")))
			ui.Box().Style(s.Width(9), s.Height(9), s.Radius(999), s.Background(s.Hex("#27c93f")))
			ui.Text(label).Style(
				s.Margin(0, 0, 0, 6),
				s.Font("monospace"),
				s.FontSize(11),
				s.TextColor(mutedFg),
				s.SingleLine(true),
			)
		})

		// Scrollable monospace log output
		ui.ScrollView().FollowEnd().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Padding(10, 12),
			s.Gap(3),
		).Children(func() {
			for _, raw := range lines {
				line := strings.ReplaceAll(raw, "\t", "    ")
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Start)).Children(func() {
					if cmd, ok := strings.CutPrefix(line, o.Prompt+" "); ok {
						ui.Text(o.Prompt).Style(
							s.Font("monospace"),
							s.FontSize(12),
							s.FontWeight(s.Bold),
							s.TextColor(s.Palette.Success),
							s.Shrink(0),
						)
						ui.Text(cmd).Style(
							s.Font("monospace"),
							s.FontSize(12),
							s.FontWeight(s.Semibold),
							s.TextColor(fg),
							s.Grow(1),
							s.MinWidth(0),
							s.Wrap(true),
						)
					} else {
						ui.Text(line).Style(
							s.Font("monospace"),
							s.FontSize(12),
							s.TextColor(fg.Alpha(0.86)),
							s.Grow(1),
							s.MinWidth(0),
							s.Wrap(true),
						)
					}
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(o.Prompt).Style(
					s.Font("monospace"),
					s.FontSize(12),
					s.FontWeight(s.Bold),
					s.TextColor(s.Palette.Success),
				)
				ui.Box().Style(s.Width(7), s.Height(13), s.Background(fg.Alpha(0.75)))
			})
		})
	})
	return root
}
