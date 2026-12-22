package agent

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/layout"
	"github.com/icepie/CrychicUI/sound"
)

// ReasoningOptions tune a Reasoning panel.
type ReasoningOptions struct {
	// Took is the thinking time; zero shows Title alone.
	Took time.Duration
	// Title is the plain header; Format words it with Took.
	Title, Format string
}

// Reasoning is a collapsible reasoning panel; height springs.
func Reasoning(body string, open *bool, o ReasoningOptions) ui.Element {
	c := ui.Current()
	if body == "" || open == nil || o.Took < 0 {
		panic("agent: Reasoning needs a body, open and a time not negative")
	}
	def(&o.Title, "Reasoning")
	def(&o.Format, "Thought for %ds")
	title := o.Title
	if o.Took > 0 {
		title = fmt.Sprintf(o.Format, int64((o.Took+time.Second/2)/time.Second))
	}
	t := c.Theme()
	openSig := ui.NewSignal(*open)
	turn := ui.AnimateTo(func() float32 { return unit(openSig.Get()) }, ui.Snappy)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	var head ui.Element
	root.Children(func() {
		head = kit.Press(ui.ButtonBase().Label(title).Style(
			s.Direction(s.Horizontal),
			s.AlignSelf(s.Start),
			s.Gap(t.Space(1.5)),
			s.Align(s.Center),
			s.Padding(t.Space(1), t.Space(2)),
			s.Radius(t.Radius),
			ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
			s.Background(s.Transparent),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		)).Checked(openSig.Get)
		head.Children(func() {
			ui.Icon(icon.Must("brain")).Style(s.Width(16), s.Height(16))
			ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true))
			ui.Icon(icon.Must("chevron-down")).Style(
				s.Width(16),
				s.Height(16),
				s.Rotate(func() float32 { return -90 + 90*turn.Get() }),
			)
		})
		ui.Show(openSig.Get, func() {
			layout.Collapse(true, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.PaddingStart(t.Space(3))).Children(func() {
					ui.Box().Style(s.Width(2), s.Radius(1), s.Background(s.Palette.Border))
					kit.Muted(body).Style(s.FontSize(t.Rem(0.9)), s.Grow(1), s.Wrap(true))
				})
			})
		})
	})
	head.OnClick(func() {
		next := !openSig.Get()
		*open = next
		openSig.Set(next)
		sound.Play(sound.Toggle)
		kit.Log("Reasoning", "open", next)
	})
	return root
}
