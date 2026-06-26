package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"sshelf/config"
)

func userAtHost(c config.Connection) string {
	port := c.Port
	if port == 0 {
		port = 22
	}
	s := c.User + "@" + c.Host
	if port != 22 {
		s += ":" + strconv.Itoa(port)
	}
	return s
}

func (m model) showDetailsPanel() bool {
	return m.width >= 78
}

func (m model) listLayout() (innerW, leftW, rightW int) {
	if m.showDetailsPanel() {
		return listInnerW, listLeftW, listRightW
	}
	innerW = m.width - 4
	if innerW < 40 {
		innerW = 40
	}
	if innerW > listInnerW {
		innerW = listInnerW
	}
	return innerW, innerW, 0
}

func (m model) selectedConn(conns []config.Connection) *config.Connection {
	if len(conns) == 0 || m.selected < 0 || m.selected >= len(conns) {
		return nil
	}
	return &conns[m.selected]
}

func (m model) connRow(d drawer, c config.Connection, sel bool) string {
	g := m.theme.Glyphs
	var ind styledSeg
	if sel {
		ind = styledSeg{text: " " + g.ind + " ", style: m.theme.Styles.Accent}
	} else {
		ind = styledSeg{text: "   ", style: m.theme.Styles.FG}
	}
	name := styledSeg{text: pad(c.Name, 11), style: m.theme.Styles.FG}
	if sel {
		name.style = m.theme.Styles.SelFG
	}
	host := styledSeg{text: pad(trunc(userAtHost(c), 22), 22), style: m.theme.Styles.Dim}
	var tag styledSeg
	if c.Shortcut != "" {
		tag = styledSeg{text: pad("["+c.Shortcut+"]", 6), style: m.theme.Styles.Green}
	} else {
		tag = styledSeg{text: "      ", style: m.theme.Styles.FG}
	}
	_, leftW, _ := m.listLayout()
	return d.field([]styledSeg{ind, name, {text: " ", style: m.theme.Styles.FG}, host, {text: " ", style: m.theme.Styles.FG}, tag}, leftW, sel)
}

func (m model) detailField(d drawer, label, value string, valStyle lipgloss.Style, width int) string {
	if label == "" {
		return d.field([]styledSeg{
			{text: " ", style: m.theme.Styles.FG},
			{text: pad(trunc(value, width-2), width-2), style: valStyle},
		}, width, false)
	}
	return d.field([]styledSeg{
		{text: " ", style: m.theme.Styles.FG},
		{text: pad(label, 9), style: m.theme.Styles.Dim},
		{text: " ", style: m.theme.Styles.FG},
		{text: pad(trunc(value, 18), 18), style: valStyle},
	}, width, false)
}

func (m model) detailPanel(d drawer, c *config.Connection, width int) []string {
	if c == nil {
		return []string{
			d.field([]styledSeg{{text: " Details", style: m.theme.Styles.Dim}}, width, false),
		}
	}
	idFile := c.IdentityFile
	if idFile == "" {
		idFile = "—"
	}
	shortcut := c.Shortcut
	if shortcut == "" {
		shortcut = "—"
	}
	desc := c.Description
	if desc == "" {
		desc = "—"
	}
	return []string{
		d.field([]styledSeg{{text: " Details", style: m.theme.Styles.Dim}}, width, false),
		m.detailField(d, "name", c.Name, m.theme.Styles.SelFG, width),
		m.detailField(d, "host", c.Host, m.theme.Styles.FG, width),
		m.detailField(d, "user", c.User, m.theme.Styles.Cyan, width),
		m.detailField(d, "port", portStr(c.Port), m.theme.Styles.Yellow, width),
		m.detailField(d, "identity", idFile, m.theme.Styles.Green, width),
		m.detailField(d, "shortcut", shortcut, m.theme.Styles.Green, width),
		d.field([]styledSeg{{text: " ", style: m.theme.Styles.FG}}, width, false),
		m.detailField(d, "", desc, m.theme.Styles.Dim, width),
	}
}

func (m model) listHeader(d drawer, innerW int, connCount int) string {
	g := m.theme.Glyphs
	head := []styledSeg{
		{text: " ", style: m.theme.Styles.FG},
		{text: g.blk, style: m.theme.Styles.Accent},
		{text: " sshelf", style: m.theme.Styles.Accent},
		{text: "  v" + m.version, style: m.theme.Styles.Dim},
	}
	countLabel := fmt.Sprintf("%d connection", connCount)
	if connCount != 1 {
		countLabel += "s"
	}
	countLabel += " "
	hr := []styledSeg{{text: countLabel, style: m.theme.Styles.Dim}}
	used := d.segWidth(head) + d.segWidth(hr)
	padN := innerW - used
	if padN < 0 {
		padN = 0
	}
	head = append(head, styledSeg{text: strings.Repeat(" ", padN), style: m.theme.Styles.FG})
	head = append(head, hr...)
	return d.field(head, innerW, false)
}

func (m model) listFooterHints(d drawer, innerW int, searchMode bool) string {
	g := m.theme.Glyphs
	if searchMode {
		filterLine := m.theme.Styles.Magenta.Render("/") + " " + m.searchInput.View()
		return d.joinLines(
			d.field([]styledSeg{{text: " ", style: m.theme.Styles.FG}, {text: filterLine, style: m.theme.Styles.FG}}, innerW, false),
			d.footerKeys(innerW, []keyHint{
				{g.up, "move", m.theme.Styles.Accent},
				{g.ent, "connect", m.theme.Styles.Accent},
				{"esc", "back", m.theme.Styles.Dim},
			}),
		)
	}
	return d.footerKeys(innerW, []keyHint{
		{g.up, "move", m.theme.Styles.Accent},
		{g.ent, "connect", m.theme.Styles.Accent},
		{"n", "new", m.theme.Styles.Green},
		{"e", "edit", m.theme.Styles.Yellow},
		{"d", "delete", m.theme.Styles.Red},
		{"/", "search", m.theme.Styles.Magenta},
		{"q", "quit", m.theme.Styles.Dim},
	})
}

func (m model) viewList(conns []config.Connection, searchMode bool) string {
	d := newDrawer(m.theme)
	innerW, leftW, rightW := m.listLayout()
	sel := m.selectedConn(conns)

	leftRows := []string{
		d.field([]styledSeg{{text: " Connections", style: m.theme.Styles.Accent}}, leftW, false),
	}
	for i, c := range conns {
		leftRows = append(leftRows, m.connRow(d, c, i == m.selected))
	}
	for len(leftRows) < 6 {
		leftRows = append(leftRows, d.field(nil, leftW, false))
	}

	var rightRows []string
	if rightW > 0 {
		rightRows = m.detailPanel(d, sel, rightW)
		for len(rightRows) < len(leftRows) {
			rightRows = append(rightRows, d.field(nil, rightW, false))
		}
	}

	var lines []string
	lines = append(lines, d.borderTop(innerW))
	lines = append(lines, d.row(m.listHeader(d, innerW, len(m.connections)), innerW))
	if rightW > 0 {
		lines = append(lines, d.borderH("", "", "", leftW, rightW))
	} else {
		lines = append(lines, d.borderMid(innerW))
	}

	for i := 0; i < len(leftRows); i++ {
		if rightW > 0 {
			lines = append(lines, d.splitRow(leftRows[i], rightRows[i], leftW, rightW))
		} else {
			lines = append(lines, d.row(leftRows[i], innerW))
		}
	}

	if rightW > 0 {
		b := m.theme.Box
		lines = append(lines, m.theme.Styles.Border.Render(b.tl2+strings.Repeat(b.h, leftW)+b.tu+strings.Repeat(b.h, rightW)+b.tr2))
	} else {
		lines = append(lines, d.borderMid(innerW))
	}

	footer := m.listFooterHints(d, innerW, searchMode)
	for _, fl := range splitLines(footer) {
		lines = append(lines, d.row(fl, innerW))
	}
	lines = append(lines, d.borderBottom(innerW))

	out := d.joinLines(lines...)
	if m.err != nil {
		out += "\n\n  error: " + m.err.Error()
	}
	return out
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}
