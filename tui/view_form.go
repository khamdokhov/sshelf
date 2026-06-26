package tui

import (
	"fmt"
	"strings"
)

func (m model) viewForm() string {
	d := newDrawer(m.theme)
	g := m.theme.Glyphs
	W := formInnerW

	title := "New connection"
	if m.formEditID != "" {
		title = "Edit connection"
	}

	head := []styledSeg{
		{text: " ", style: m.theme.Styles.FG},
		{text: g.blk, style: m.theme.Styles.Accent},
		{text: " " + title, style: m.theme.Styles.SelFG},
	}
	progress := fmt.Sprintf("field %d/%d ", m.formFocus+1, formFieldCount)
	hr := []styledSeg{{text: progress, style: m.theme.Styles.Dim}}
	used := d.segWidth(head) + d.segWidth(hr)
	padN := W - used
	if padN < 0 {
		padN = 0
	}
	head = append(head, styledSeg{text: strings.Repeat(" ", padN), style: m.theme.Styles.FG})
	head = append(head, hr...)

	var rows []string
	for i := 0; i < formFieldCount; i++ {
		rows = append(rows, m.formRow(d, i))
	}

	foot := d.footerKeys(W, []keyHint{
		{"Tab", "next", m.theme.Styles.Accent},
		{"S-Tab", "prev", m.theme.Styles.Magenta},
		{g.ent, "save", m.theme.Styles.Green},
		{"Esc", "cancel", m.theme.Styles.Red},
	})

	var lines []string
	lines = append(lines, d.borderTop(W))
	lines = append(lines, d.row(d.field(head, W, false), W))
	lines = append(lines, d.borderMid(W))
	lines = append(lines, d.row(d.field(nil, W, false), W))
	for _, r := range rows {
		lines = append(lines, d.row(r, W))
	}
	lines = append(lines, d.row(d.field(nil, W, false), W))
	lines = append(lines, d.borderMid(W))
	lines = append(lines, d.row(foot, W))
	lines = append(lines, d.borderBottom(W))

	out := d.joinLines(lines...)
	if m.err != nil {
		out += "\n\n  error: " + m.err.Error()
	}
	return out
}

func (m model) formRow(d drawer, idx int) string {
	active := idx == m.formFocus
	labelStyle := m.theme.Styles.Dim
	valStyle := m.theme.Styles.FG
	if active {
		labelStyle = m.theme.Styles.Accent
		valStyle = m.theme.Styles.SelFG
	}
	switch idx {
	case 3:
		if !active {
			valStyle = m.theme.Styles.Yellow
		}
	case 4, 6:
		if !active {
			valStyle = m.theme.Styles.Green
		}
	case 5:
		if !active {
			valStyle = m.theme.Styles.Dim
		}
	}

	val := m.formValues[idx]
	if idx == m.formFocus {
		val = m.formInput.View()
	} else if idx == 5 && val != "" {
		val = "********"
	} else if val == "" {
		val = ""
	}

	segs := []styledSeg{
		{text: " ", style: m.theme.Styles.FG},
		{text: pad(formLabels[idx], 14), style: labelStyle},
		{text: val, style: valStyle},
	}
	if active {
		segs = append(segs, styledSeg{text: m.theme.Glyphs.blk, style: m.theme.Styles.Accent})
	}
	return d.field(segs, formInnerW, false)
}
