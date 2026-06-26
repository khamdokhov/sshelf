package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"sshelf/config"
	"sshelf/ssh"
	"sshelf/tui"
)

var version = "0.2.1"

func main() {
	if os.Getenv("SSHELF_ASKPASS") == "1" {
		fmt.Println(os.Getenv("SSHELF_ASKPASS_SECRET"))
		os.Exit(0)
	}

	if len(os.Args) == 2 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Println("sshelf", version)
		os.Exit(0)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "sshelf: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) > 1 {
		shortcut := os.Args[1]
		var found *config.Connection
		for i := range cfg.Connections {
			if cfg.Connections[i].Shortcut == shortcut {
				found = &cfg.Connections[i]
				break
			}
		}
		if found == nil {
			fmt.Fprintf(os.Stderr, "sshelf: no connection with shortcut %q\n", shortcut)
			os.Exit(1)
		}
		tui.PrintShortcutHandoff(os.Stderr, found)
		if err := ssh.Connect(found); err != nil {
			fmt.Fprintf(os.Stderr, "sshelf: %v\n", err)
			os.Exit(1)
		}
		return
	}

	p := tea.NewProgram(tui.NewModel(cfg, version), tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "sshelf: %v\n", err)
		os.Exit(1)
	}
	if m, ok := final.(interface{ PendingConnection() *config.Connection }); ok {
		if c := m.PendingConnection(); c != nil {
			tui.PrintHandoff(os.Stderr, c, true)
			if err := ssh.Connect(c); err != nil {
				fmt.Fprintf(os.Stderr, "sshelf: %v\n", err)
				os.Exit(1)
			}
		}
	}
}
