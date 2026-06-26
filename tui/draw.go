package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	listInnerW  = 76
	listLeftW   = 45
	listRightW  = 30
	formInnerW  = 58
	deleteInnerW = 58
)

type styledSeg struct {
	text  string
	style lipgloss.Style
	sel   bool
}

type keyHint struct {
	key   string
	label string
	style lipgloss.Style
}

type drawer struct {
	theme Theme
}

func newDrawer(theme Theme) drawer {
	return drawer{theme: theme}
}

func pad(s string, n int) string {
	s = string([]rune(s))
	if len(s) >= n {
		return string([]rune(s)[:n])
	}
	return s + strings.Repeat(" ", n-len(s))
}

func trunc(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

func (d drawer) segWidth(segs []styledSeg) int {
	n := 0
	for _, s := range segs {
		n += lipgloss.Width(s.text)
	}
	return n
}

func (d drawer) renderSegs(segs []styledSeg) string {
	var b strings.Builder
	for _, s := range segs {
		st := s.style
		if s.sel {
			st = d.theme.Styles.SelBG.Copy().Inherit(st)
		}
		b.WriteString(st.Render(s.text))
	}
	return b.String()
}

func (d drawer) field(segs []styledSeg, width int, selected bool) string {
	out := make([]styledSeg, len(segs))
	copy(out, segs)
	if selected {
		for i := range out {
			out[i].sel = true
			if d.theme.Palette.mono {
				out[i].style = d.theme.Styles.SelFG
			}
		}
	}
	used := d.segWidth(out)
	if used < width {
		out = append(out, styledSeg{text: strings.Repeat(" ", width-used), sel: selected})
	}
	return d.renderSegs(out)
}

func (d drawer) borderH(left, mid, right string, wLeft, wRight int) string {
	b := d.theme.Box
	if wRight == 0 {
		return d.theme.Styles.Border.Render(b.tl2 + strings.Repeat(b.h, wLeft) + b.tr2)
	}
	return d.theme.Styles.Border.Render(b.tl2 + strings.Repeat(b.h, wLeft) + b.td + strings.Repeat(b.h, wRight) + b.tr2)
}

func (d drawer) borderTop(w int) string {
	b := d.theme.Box
	return d.theme.Styles.Border.Render(b.tl + strings.Repeat(b.h, w) + b.tr)
}

func (d drawer) borderBottom(w int) string {
	b := d.theme.Box
	return d.theme.Styles.Border.Render(b.bl + strings.Repeat(b.h, w) + b.br)
}

func (d drawer) borderMid(w int) string {
	b := d.theme.Box
	return d.theme.Styles.Border.Render(b.tl2 + strings.Repeat(b.h, w) + b.tr2)
}

func (d drawer) row(inner string, totalW int) string {
	b := d.theme.Box
	v := d.theme.Styles.Border.Render(b.v)
	innerW := totalW
	if lipgloss.Width(inner) < innerW {
		inner = inner + strings.Repeat(" ", innerW-lipgloss.Width(inner))
	}
	return v + inner + v
}

func (d drawer) splitRow(left, right string, leftW, rightW int) string {
	b := d.theme.Box
	v := d.theme.Styles.Border.Render(b.v)
	if lipgloss.Width(left) < leftW {
		left += strings.Repeat(" ", leftW-lipgloss.Width(left))
	}
	if rightW > 0 {
		if lipgloss.Width(right) < rightW {
			right += strings.Repeat(" ", rightW-lipgloss.Width(right))
		}
		return v + left + v + right + v
	}
	totalW := leftW + rightW + 1
	if lipgloss.Width(left) < totalW {
		left += strings.Repeat(" ", totalW-lipgloss.Width(left))
	}
	return v + left + v
}

func (d drawer) footerKeys(width int, hints []keyHint) string {
	segs := []styledSeg{{text: " ", style: d.theme.Styles.FG}}
	for _, h := range hints {
		segs = append(segs,
			styledSeg{text: h.key, style: h.style},
			styledSeg{text: " " + h.label + "  ", style: d.theme.Styles.Dim},
		)
	}
	return d.field(segs, width, false)
}

func (d drawer) joinLines(lines ...string) string {
	return strings.Join(lines, "\n")
}
