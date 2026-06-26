//go:build windows

package ssh

import (
	"fmt"
	"os"
	"os/exec"
)

const (
	envAskpass       = "SSHELF_ASKPASS"
	envAskpassSecret = "SSHELF_ASKPASS_SECRET"
)

func runPasswordAuth(cmd *exec.Cmd, password string) error {
	return runWithAskpass(cmd, password)
}

func runWithAskpass(cmd *exec.Cmd, password string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("askpass: %w", err)
	}

	cmd.Env = append(os.Environ(),
		"SSH_ASKPASS="+exe,
		"SSH_ASKPASS_REQUIRE=force",
		envAskpass+"=1",
		envAskpassSecret+"="+password,
	)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	defer os.Unsetenv(envAskpassSecret)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh: %w", err)
	}
	return nil
}
