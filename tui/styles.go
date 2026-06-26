package tui

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type paletteName int

const (
	paletteTruecolor paletteName = iota
	paletteANSI16
	paletteMono
)

type charsetName int

const (
	charsetUnicode charsetName = iota
	charsetASCII
)

type palette struct {
	mono   bool
	bg     string
	fg     string
	dim    string
	accent string
	cyan   string
	green  string
	red    string
	yellow string
	magenta string
	sel    string
	selFg  string
	border string
	block  string
}

type boxChars struct {
	tl, tr, bl, br, h, v, td, tu, tl2, tr2 string
}

type glyphs struct {
	ind, chk, cur, up, ent, sep, ell, blk string
}

type Theme struct {
	Palette palette
	Box     boxChars
	Glyphs  glyphs
	Styles  Styles
}

type Styles struct {
	FG      lipgloss.Style
	Dim     lipgloss.Style
	Accent  lipgloss.Style
	Cyan    lipgloss.Style
	Green   lipgloss.Style
	Red     lipgloss.Style
	Yellow  lipgloss.Style
	Magenta lipgloss.Style
	SelFG   lipgloss.Style
	SelBG   lipgloss.Style
	Border  lipgloss.Style
	Bold    lipgloss.Style
}

func DetectTheme() Theme {
	pName, cName := detectPaletteCharset()
	return buildTheme(pName, cName)
}

func detectPaletteCharset() (paletteName, charsetName) {
	termName := strings.ToLower(os.Getenv("TERM"))
	if termName == "dumb" || termName == "" {
		return paletteMono, charsetASCII
	}

	switch termenv.ColorProfile() {
	case termenv.Ascii:
		return paletteMono, charsetASCII
	case termenv.ANSI:
		return paletteANSI16, charsetUnicode
	default:
		return paletteTruecolor, charsetUnicode
	}
}

func palettes() map[paletteName]palette {
	return map[paletteName]palette{
		paletteTruecolor: {
			bg: "#16161e", fg: "#a9b1d6", dim: "#565f89", accent: "#7dcfff", cyan: "#7dcfff",
			green: "#9ece6a", red: "#f7768e", yellow: "#e0af68", magenta: "#bb9af7",
			sel: "#283457", selFg: "#c0caf5", border: "#3b3b58", block: "#7dcfff",
		},
		paletteANSI16: {
			bg: "#0c0c0c", fg: "#cccccc", dim: "#767676", accent: "#3b8eea", cyan: "#11a8cd",
			green: "#0dbc79", red: "#cd3131", yellow: "#e5e510", magenta: "#bc3fbc",
			sel: "#264f78", selFg: "#ffffff", border: "#767676", block: "#3b8eea",
		},
		paletteMono: {
			mono: true, bg: "#08110a", fg: "#33cf5a", dim: "#1f7a39", accent: "#33cf5a", cyan: "#33cf5a",
			green: "#33cf5a", red: "#33cf5a", yellow: "#33cf5a", magenta: "#33cf5a",
			sel: "#33cf5a", selFg: "#08110a", border: "#1f7a39", block: "#33cf5a",
		},
	}
}

func charsets() map[charsetName]struct{ g glyphs; b boxChars } {
	return map[charsetName]struct{ g glyphs; b boxChars }{
		charsetUnicode: {
			g: glyphs{ind: "›", chk: "✔", cur: "█", up: "↑↓", ent: "⏎", sep: "·", ell: "…", blk: "█"},
			b: boxChars{tl: "╭", tr: "╮", bl: "╰", br: "╯", h: "─", v: "│", td: "┬", tu: "┴", tl2: "├", tr2: "┤"},
		},
		charsetASCII: {
			g: glyphs{ind: ">", chk: "*", cur: "_", up: "jk", ent: "Ent", sep: "-", ell: "...", blk: "#"},
			b: boxChars{tl: "+", tr: "+", bl: "+", br: "+", h: "-", v: "|", td: "+", tu: "+", tl2: "+", tr2: "+"},
		},
	}
}

func buildTheme(pName paletteName, cName charsetName) Theme {
	p := palettes()[pName]
	cs := charsets()[cName]
	s := Styles{
		FG:      lipgloss.NewStyle().Foreground(lipgloss.Color(p.fg)),
		Dim:     lipgloss.NewStyle().Foreground(lipgloss.Color(p.dim)),
		Accent:  lipgloss.NewStyle().Foreground(lipgloss.Color(p.accent)).Bold(true),
		Cyan:    lipgloss.NewStyle().Foreground(lipgloss.Color(p.cyan)),
		Green:   lipgloss.NewStyle().Foreground(lipgloss.Color(p.green)),
		Red:     lipgloss.NewStyle().Foreground(lipgloss.Color(p.red)),
		Yellow:  lipgloss.NewStyle().Foreground(lipgloss.Color(p.yellow)),
		Magenta: lipgloss.NewStyle().Foreground(lipgloss.Color(p.magenta)),
		SelFG:   lipgloss.NewStyle().Foreground(lipgloss.Color(p.selFg)).Bold(true),
		SelBG:   lipgloss.NewStyle().Background(lipgloss.Color(p.sel)).Foreground(lipgloss.Color(p.selFg)),
		Border:  lipgloss.NewStyle().Foreground(lipgloss.Color(p.border)),
		Bold:    lipgloss.NewStyle().Bold(true),
	}
	return Theme{Palette: p, Box: cs.b, Glyphs: cs.g, Styles: s}
}

// StylesForHandoff returns theme styles for stderr output outside the TUI.
func StylesForHandoff() Styles {
	return DetectTheme().Styles
}
