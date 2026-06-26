package ssh

import (
	"testing"

	"sshelf/config"
)

func TestExpandIdentityPath(t *testing.T) {
	t.Setenv("HOME", "/home/testuser")
	t.Setenv("USERPROFILE", `C:\Users\testuser`)

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "tilde only unix", in: "~", want: "/home/testuser"},
		{name: "tilde slash", in: "~/.ssh/id_rsa", want: "/home/testuser/.ssh/id_rsa"},
		{name: "absolute unix", in: "/etc/ssh/key", want: "/etc/ssh/key"},
		{name: "absolute windows", in: `C:\Users\testuser\.ssh\id_ed25519`, want: `C:\Users\testuser\.ssh\id_ed25519`},
		{name: "relative", in: ".ssh/id_rsa", want: ".ssh/id_rsa"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := expandIdentityPath(tt.in); got != tt.want {
				t.Errorf("expandIdentityPath(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestBuildSSHArgs(t *testing.T) {
	t.Setenv("HOME", "/home/testuser")

	tests := []struct {
		name string
		conn config.Connection
		want []string
	}{
		{
			name: "defaults",
			conn: config.Connection{User: "ubuntu", Host: "10.0.0.1"},
			want: []string{"ubuntu@10.0.0.1"},
		},
		{
			name: "custom port",
			conn: config.Connection{User: "root", Host: "example.com", Port: 2222},
			want: []string{"-p", "2222", "root@example.com"},
		},
		{
			name: "identity file",
			conn: config.Connection{User: "deploy", Host: "host", IdentityFile: "~/.ssh/id_rsa"},
			want: []string{"-i", "/home/testuser/.ssh/id_rsa", "deploy@host"},
		},
		{
			name: "port and identity",
			conn: config.Connection{User: "u", Host: "h", Port: 8022, IdentityFile: "/keys/pem"},
			want: []string{"-p", "8022", "-i", "/keys/pem", "u@h"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildSSHArgs(&tt.conn)
			if len(got) != len(tt.want) {
				t.Fatalf("buildSSHArgs() = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("buildSSHArgs()[%d] = %q, want %q (full: %v)", i, got[i], tt.want[i], got)
				}
			}
		})
	}
}
