package ssh

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"sshelf/config"
)

func Connect(c *config.Connection) error {
	if _, err := exec.LookPath("ssh"); err != nil {
		return fmt.Errorf("ssh not found in PATH: install OpenSSH client and ensure ssh is available")
	}

	args := buildSSHArgs(c)
	cmd := exec.Command("ssh", args...)

	if c.Password == "" {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("ssh: %w", err)
		}
		return nil
	}
	return runPasswordAuth(cmd, c.Password)
}

// CommandLine returns a human-readable ssh command for display purposes.
func CommandLine(c *config.Connection) string {
	return "ssh " + strings.Join(buildSSHArgs(c), " ")
}

func buildSSHArgs(c *config.Connection) []string {
	port := c.Port
	if port == 0 {
		port = 22
	}
	args := []string{}
	if port != 22 {
		args = append(args, "-p", fmt.Sprintf("%d", port))
	}
	if c.IdentityFile != "" {
		args = append(args, "-i", expandIdentityPath(c.IdentityFile))
	}
	args = append(args, fmt.Sprintf("%s@%s", c.User, c.Host))
	return args
}
