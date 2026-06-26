package tui

import (
	"github.com/charmbracelet/lipgloss"
	"sshelf/config"
)

func (m model) viewDelete(conns []config.Connection) string {
	d := newDrawer(m.theme)
	g := m.theme.Glyphs
	W := deleteInnerW

	var lines []string
	lines = append(lines, d.borderTop(W))
	head := []styledSeg{
		{text: " ", style: m.theme.Styles.FG},
		{text: g.blk, style: m.theme.Styles.Accent},
		{text: " sshelf", style: m.theme.Styles.Accent},
		{text: "  v" + m.version, style: m.theme.Styles.Dim},
	}
	lines = append(lines, d.row(d.field(head, W, false), W))
	lines = append(lines, d.row(d.field(nil, W, false), W))

	for i, c := range conns {
		lines = append(lines, d.row(m.deleteRow(d, c, i == m.selected), W))
	}
	lines = append(lines, d.row(d.field(nil, W, false), W))

	name := ""
	if len(conns) > 0 && m.selected < len(conns) {
		name = conns[m.selected].Name
	}
	prompt := d.deletePrompt(W, name)
	lines = append(lines, d.row(prompt, W))
	lines = append(lines, d.borderBottom(W))

	out := d.joinLines(lines...)
	if m.err != nil {
		out += "\n\n  error: " + m.err.Error()
	}
	return out
}

func (m model) deleteRow(d drawer, c config.Connection, mark bool) string {
	g := m.theme.Glyphs
	host := userAtHost(c)
	W := deleteInnerW
	if mark {
		redBold := m.theme.Styles.Red.Bold(true)
		return d.field([]styledSeg{
			{text: " " + g.ind + " ", style: redBold},
			{text: pad(c.Name, 12), style: redBold},
			{text: trunc(host, W-16), style: redBold},
		}, W, false)
	}
	return d.field([]styledSeg{
		{text: "   ", style: m.theme.Styles.FG},
		{text: pad(c.Name, 12), style: m.theme.Styles.Dim},
		{text: trunc(host, W-16), style: m.theme.Styles.Dim},
	}, W, false)
}

func (d drawer) deletePrompt(width int, name string) string {
	bg := lipgloss.Color(d.theme.Palette.border)
	fg := d.theme.Styles.SelFG.Copy().Background(bg)
	dim := d.theme.Styles.Dim.Copy().Background(bg)
	red := d.theme.Styles.Red.Copy().Background(bg).Bold(true)

	segs := []styledSeg{
		{text: " Delete ", style: fg},
		{text: `"` + name + `"`, style: red},
		{text: " ?  ", style: fg},
		{text: "y", style: red},
		{text: " yes   ", style: dim},
		{text: "n", style: fg},
		{text: " no", style: dim},
	}
	return d.field(segs, width, false)
}
