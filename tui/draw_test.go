package tui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"sshelf/config"
)

func TestPad(t *testing.T) {
	if got := pad("ab", 5); got != "ab   " {
		t.Fatalf("pad: got %q", got)
	}
	if got := pad("hello world", 5); got != "hello" {
		t.Fatalf("trunc pad: got %q", got)
	}
}

func TestTrunc(t *testing.T) {
	if got := trunc("hello", 10); got != "hello" {
		t.Fatalf("got %q", got)
	}
	if got := trunc("hello world", 8); got != "hello w…" {
		t.Fatalf("got %q", got)
	}
}

func TestFieldWidth(t *testing.T) {
	theme := buildTheme(paletteTruecolor, charsetUnicode)
	d := newDrawer(theme)
	line := d.field([]styledSeg{
		{text: "abc", style: theme.Styles.FG},
	}, 10, false)
	if w := lipgloss.Width(line); w != 10 {
		t.Fatalf("field width: got %d want 10 (%q)", w, line)
	}
}

func TestUserAtHost(t *testing.T) {
	c := config.Connection{User: "ubuntu", Host: "10.0.0.1", Port: 22}
	if got := userAtHost(c); got != "ubuntu@10.0.0.1" {
		t.Fatalf("got %q", got)
	}
	c.Port = 2222
	if got := userAtHost(c); got != "ubuntu@10.0.0.1:2222" {
		t.Fatalf("got %q", got)
	}
}

func TestPrintHandoffPlain(t *testing.T) {
	var buf bytes.Buffer
	c := &config.Connection{Name: "prod", User: "ubuntu", Host: "192.168.1.10", Port: 22}
	PrintHandoff(&buf, c, true)
	out := buf.String()
	for _, want := range []string{"exiting sshelf", "starting ssh", "prod", "ubuntu@192.168.1.10", "$ ssh"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output %q missing %q", out, want)
		}
	}
}

func TestPrintHandoffShortcutSkipsExit(t *testing.T) {
	var buf bytes.Buffer
	c := &config.Connection{Name: "prod", User: "ubuntu", Host: "192.168.1.10"}
	PrintHandoff(&buf, c, false)
	out := buf.String()
	if strings.Contains(out, "exiting sshelf") {
		t.Fatalf("shortcut handoff should not print exiting: %q", out)
	}
	if !strings.Contains(out, "starting ssh") {
		t.Fatalf("missing starting line: %q", out)
	}
}

func TestBuildThemePalettes(t *testing.T) {
	for _, p := range []paletteName{paletteTruecolor, paletteANSI16, paletteMono} {
		th := buildTheme(p, charsetUnicode)
		if th.Styles.Accent.Render("x") == "" {
			t.Fatalf("empty accent for palette %d", p)
		}
	}
}
