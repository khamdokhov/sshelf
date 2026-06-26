package ssh

import (
	"strings"
	"testing"

	"sshelf/config"
)

func TestCommandLine(t *testing.T) {
	c := &config.Connection{
		User:         "ubuntu",
		Host:         "192.168.1.10",
		Port:         22,
		IdentityFile: "~/.ssh/id_rsa",
	}
	got := CommandLine(c)
	if !strings.HasPrefix(got, "ssh ") {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(got, "ubuntu@192.168.1.10") {
		t.Fatalf("got %q", got)
	}
	if strings.Contains(got, "-p") {
		t.Fatalf("default port should be omitted: %q", got)
	}
	if !strings.Contains(got, "-i") {
		t.Fatalf("identity missing: %q", got)
	}
}

func TestCommandLineCustomPort(t *testing.T) {
	c := &config.Connection{User: "root", Host: "example.com", Port: 2222}
	got := CommandLine(c)
	if !strings.Contains(got, "-p 2222") {
		t.Fatalf("got %q", got)
	}
}
