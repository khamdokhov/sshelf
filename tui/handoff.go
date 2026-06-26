package tui

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"golang.org/x/term"

	"sshelf/config"
	"sshelf/ssh"
)

// PrintHandoff writes styled transition messages to w before starting ssh.
func PrintHandoff(w io.Writer, c *config.Connection, fromTUI bool) {
	s := StylesForHandoff()
	port := c.Port
	if port == 0 {
		port = 22
	}
	target := fmt.Sprintf("%s  %s:%d", c.Name, c.User+"@"+c.Host, port)
	cmdLine := "$ " + ssh.CommandLine(c)

	useColor := false
	if f, ok := w.(*os.File); ok {
		useColor = term.IsTerminal(int(f.Fd()))
	}

	write := func(line string) {
		fmt.Fprintln(w, line)
	}

	if useColor {
		if fromTUI {
			write("  " + s.Dim.Render("exiting sshelf"))
		}
		write("  " + s.Dim.Render("starting ssh  ") + s.Accent.Render(c.Name) + s.Dim.Render("  ") + s.Cyan.Render(c.User+"@"+c.Host) + s.Dim.Render(":"+strconv.Itoa(port)))
		write("  " + s.Dim.Render(cmdLine))
		return
	}

	if fromTUI {
		write("  exiting sshelf")
	}
	write("  starting ssh  " + target)
	write("  " + cmdLine)
}

// PrintShortcutHandoff writes a single starting line for CLI shortcut invocations.
func PrintShortcutHandoff(w io.Writer, c *config.Connection) {
	PrintHandoff(w, c, false)
}
