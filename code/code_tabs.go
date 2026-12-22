package code

import (
	"fmt"
	"path"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// CodeFile is one tab of a CodeTabs view.
type CodeFile struct {
	Name, Lang, Code string
}

// CodeTabs shows files as tabs over numbered code.
func CodeTabs(files []CodeFile, current *int) ui.Element {
	if len(files) == 0 || current == nil || *current < 0 || *current >= len(files) {
		panic(fmt.Sprintf("code: CodeTabs needs files and a tab, got %d of %d", deref(current), len(files)))
	}
	seen := map[string]bool{}
	for _, f := range files {
		if f.Name == "" || f.Code == "" || seen[f.Name] {
			panic(fmt.Sprintf("code: CodeTabs file %q needs a unique name and code", f.Name))
		}
		seen[f.Name] = true
	}
	c := ui.Current()
	t := c.Theme()
	cur := ui.NewSignal(*current)
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(t.Radius),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Role(ui.RoleGroup)
	root.Children(func() {
		ui.ScrollView().Style(
			s.Direction(s.Horizontal),
			s.Width(s.Fill),
			s.Background(s.Palette.SurfaceHover),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
		).FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
			for i, file := range files {
				idx, f := i, file
				b := kit.Press(ui.ButtonBase().Key(f.Name).Label(f.Name).Style(
					s.Padding(t.Space(2), t.Space(3)),
					ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
					s.Background(func() s.Color {
						if cur.Get() == idx {
							return s.Palette.Surface
						}
						return s.Palette.SurfaceHover
					}),
					s.TextColor(func() s.Color {
						if cur.Get() == idx {
							return s.Palette.Text
						}
						return s.Palette.TextMuted
					}),
					s.Hover(s.TextColor(s.Palette.Text)),
				)).Checked(func() bool { return cur.Get() == idx }).Role(ui.RoleTab)
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(glyphFor(f.Name))).Style(s.Width(14), s.Height(14), s.NoShrink(true))
						ui.Text(f.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					if cur.Get() != idx {
						*current = idx
						cur.Set(idx)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("CodeTabs", "selected", "index", idx)
					}
				})
			}
		})
		ui.Dynamic(func() {
			f := files[cur.Get()]
			ui.Column().Key("body." + f.Name).Style(s.Width(s.Fill), s.Padding(t.Space(3)), kit.Enter).Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(420)).Children(func() {
					ui.Text(f.Code).Style(s.Font("monospace"), s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.Wrap(true))
				})
			})
		})
	})
	return root
}

func deref(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}

func glyphFor(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".go", ".js", ".ts", ".py", ".rs", ".c", ".css", ".html", ".json", ".toml", ".yaml", ".yml":
		return "file-code"
	case ".md", ".txt":
		return "file-text"
	}
	return "file"
}
