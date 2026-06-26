//go:build !windows

package ssh

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/creack/pty"
	"golang.org/x/term"
)

var passwordPromptSubstrings = []string{"password:", "passphrase for key", "пароль"}

func runPasswordAuth(cmd *exec.Cmd, password string) error {
	return runWithPTY(cmd, password)
}

func runWithPTY(cmd *exec.Cmd, password string) error {
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return fmt.Errorf("pty: %w", err)
	}
	defer ptmx.Close()

	if fd := int(os.Stdin.Fd()); term.IsTerminal(fd) {
		_ = pty.InheritSize(os.Stdin, ptmx)
	}

	var oldState *term.State
	if fd := int(os.Stdin.Fd()); term.IsTerminal(fd) {
		oldState, err = term.MakeRaw(fd)
		if err != nil {
			return fmt.Errorf("terminal: %w", err)
		}
		defer func() { _ = term.Restore(fd, oldState) }()
	}

	passwordSent := false
	var tail []byte
	const lookback = 128

	go func() {
		buf := make([]byte, 256)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				_, _ = os.Stdout.Write(buf[:n])
				tail = append(tail, buf[:n]...)
				if len(tail) > lookback {
					tail = tail[len(tail)-lookback:]
				}
				if !passwordSent {
					lower := strings.ToLower(string(tail))
					for _, sub := range passwordPromptSubstrings {
						if strings.Contains(lower, sub) {
							_, _ = ptmx.Write([]byte(password + "\n"))
							passwordSent = true
							break
						}
					}
				}
			}
			if err != nil {
				return
			}
		}
	}()

	_, _ = io.Copy(ptmx, os.Stdin)

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("ssh: %w", err)
	}
	return nil
}
