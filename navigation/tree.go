package navigation

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// Node is a labeled destination; nil Children makes a leaf.
type Node struct {
	Label    string
	Children []Node
}

// nodes checks labels: present, slash-free, unique among siblings.
func nodes(component string, list []Node) {
	seen := map[string]bool{}
	for _, n := range list {
		if n.Label == "" || strings.Contains(n.Label, "/") || seen[n.Label] {
			panic(fmt.Sprintf("navigation: %s labels must be present, slash-free and unique among siblings: %q", component, n.Label))
		}
		seen[n.Label] = true
		nodes(component, n.Children)
	}
}

// branch is one tree build: shared state for every row.
type branch struct {
	component string
	root      ui.Element
	open      map[string]bool
	chosen    *string
	chosenSig *ui.Signal[string]
	glyph     func(n Node, open bool) string
	cue       sound.Cue
}

// rows builds list as indented rows under parent.
func (b branch) rows(list []Node, parent string, depth int) {
	c := ui.Current()
	t := c.Theme()
	turn := float32(90)
	if c.Direction() == ui.RightToLeft {
		turn = -90
	}
	for _, node := range list {
		n := node
		path := n.Label
		if parent != "" {
			path = parent + "/" + n.Label
		}
		folder := n.Children != nil
		openSig := ui.NewSignal(b.open[path])
		r := kit.Press(ui.ButtonBase().Key(path).Label(n.Label).Style(
			s.Width(s.Fill),
			s.Radius(t.Radius),
			kit.Enter,
			ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
			s.Background(func() s.Color {
				if b.chosenSig.Get() == path {
					return s.Palette.Accent.Alpha(0.12)
				}
				return s.Transparent
			}),
			s.Hover(s.Background(func() s.Color {
				if b.chosenSig.Get() == path {
					return s.Palette.Accent.Alpha(0.12)
				}
				return s.Palette.SurfaceHover
			})),
		))
		if folder {
			r.Expanded(openSig.Get)
		} else {
			r.Checked(func() bool { return b.chosenSig.Get() == path })
		}
		toggle := func(to bool) {
			if folder && to != openSig.Get() {
				b.open[path] = to
				openSig.Set(to)
				b.root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log(b.component, "toggled", "depth", depth, "open", to)
			}
		}
		chevronTurn := ui.AnimateTo(func() float32 { return unit(openSig.Get()) }, ui.Snappy)
		r.Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Gap(t.Space(1.5)),
				s.Align(s.Center),
				s.Padding(t.Space(1.5), t.Space(2), t.Space(1.5), t.Space(2)+float32(depth)*t.Space(4)),
			).Children(func() {
				arrow := ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true))
				if folder {
					arrow.Style(s.Rotate(func() float32 { return turn * chevronTurn.Get() })).Children(func() {
						ui.Icon(icon.Must("chevron-right")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
					})
				}
				if b.glyph != nil {
					ui.Icon(icon.Must(b.glyph(n, openSig.Get()))).Style(s.Width(16), s.Height(16))
				}
				ui.Text(n.Label).Style(s.SingleLine(true))
			})
		})
		r.OnClick(func() {
			if folder {
				toggle(!openSig.Get())
			} else if path != b.chosenSig.Get() {
				*b.chosen = path
				b.chosenSig.Set(path)
				b.root.SetChanged()
				sound.Play(b.cue)
				kit.Log(b.component, "chose", "depth", depth)
			}
		})
		if folder {
			ui.Show(openSig.Get, func() {
				b.rows(n.Children, path, depth+1)
			})
		}
	}
}

// tree lays nodes out as indented rows.
func tree(component, label string, list []Node, chosen *string, open map[string]bool, glyph func(Node, bool) string, cue sound.Cue) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || chosen == nil || open == nil {
		panic(fmt.Sprintf("navigation: %s needs a label, nodes, a choice and an open set", component))
	}
	nodes(component, list)
	t := c.Theme()
	chosenSig := ui.NewSignal(*chosen)
	root := ui.Column().Style(s.Width(t.Space(64)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	root.Children(func() {
		branch{component, root, open, chosen, chosenSig, glyph, cue}.rows(list, "", 0)
	})
	return root
}
