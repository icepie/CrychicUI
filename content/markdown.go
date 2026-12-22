package content

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MarkdownOptions title the view; an empty Title hides the bar.
type MarkdownOptions struct{ Title string }

// Markdown is a styled view of Markdown text.
func Markdown(src string, o MarkdownOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(src) == "" {
		panic(fmt.Sprintf("content: Markdown %q needs text", o.Title))
	}
	t := c.Theme()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	opts := &markdown.Options{}
	return root.Children(func() {
		if o.Title != "" {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Gap(t.Space(2)),
				s.Align(s.Center),
				s.Padding(t.Space(2.5), t.Space(4)),
				s.Background(s.Palette.SurfaceHover),
				s.BorderColor(s.Palette.Border),
				s.BorderWidth(0, 0, 1, 0),
			).Children(func() {
				glyph("file-text", 16).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(o.Title).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
		ui.Column().Key("body").Style(s.Width(s.Fill), s.Padding(t.Space(5))).Children(func() {
			markdown.View(src, opts).Style(s.Width(s.Fill))
		})
	})
}
