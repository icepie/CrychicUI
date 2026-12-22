package agent

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/layout"
	"github.com/icepie/CrychicUI/sound"
)

// ToolCallOptions word the states and the input heading.
type ToolCallOptions struct {
	Pending, Running, Done, Failed, Input string
}

// ToolCall shows a tool name, arguments and status; it expands.
func ToolCall(name, args string, state StepState, open *bool, o ToolCallOptions) ui.Element {
	c := ui.Current()
	if name == "" || open == nil || state > StepFailed {
		panic(fmt.Sprintf("agent: ToolCall %q needs a name, open and a known state, got %d", name, state))
	}
	def(&o.Pending, "Pending")
	def(&o.Running, "Running")
	def(&o.Done, "Done")
	def(&o.Failed, "Failed")
	def(&o.Input, "Input")
	t := c.Theme()
	openSig := ui.NewSignal(*open)
	turn := ui.AnimateTo(func() float32 { return unit(openSig.Get()) }, ui.Snappy)
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	var head ui.Element
	root.Children(func() {
		head = ui.ButtonBase().Label(name).Style(
			s.Direction(s.Horizontal),
			s.Width(s.Fill),
			s.Gap(t.Space(2)),
			s.Align(s.Center),
			s.Padding(t.Space(2), t.Space(3)),
			ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).Checked(openSig.Get)
		head.Children(func() {
			mark(state)
			ui.Icon(icon.Must("wrench")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			ui.Text(name).Style(s.FontWeight(s.Bold), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.SingleLine(true))
			kit.Muted(args).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.SingleLine(true))
			stateBadge(state, o.Pending, o.Running, o.Done, o.Failed)
			ui.Icon(icon.Must("chevron-down")).Style(
				s.Width(16),
				s.Height(16),
				s.TextColor(s.Palette.TextMuted),
				s.Rotate(func() float32 { return 180 * turn.Get() }),
			)
		})
		ui.Show(openSig.Get, func() {
			layout.Collapse(true, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2), t.Space(3), t.Space(3))).Children(func() {
					kit.Muted(o.Input).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
					text := args
					if text == "" {
						text = "{}"
					}
					ui.Text(text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Surface))
				})
			})
		})
	})
	head.OnClick(func() {
		next := !openSig.Get()
		*open = next
		openSig.Set(next)
		sound.Play(sound.Toggle)
		kit.Log("ToolCall", "open", next)
	})
	return root
}
