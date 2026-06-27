# sshelf

Terminal UI for managing SSH connections. Servers are configured once; subsequent connections are made from the list or via a shortcut.

[GitHub](https://github.com/khamdokhov/sshelf)

---

## Install

### macOS

**Homebrew:**

```bash
brew tap khamdokhov/sshelf
brew trust khamdokhov/sshelf
brew install sshelf
```

Homebrew 6.0+ requires trusting third-party taps before install. See [Tap Trust](https://docs.brew.sh/Tap-Trust).

**From source** (Go 1.21+):

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
go build -o sshelf .
mv sshelf /usr/local/bin/   # or ~/go/bin
```

**Requirements:** OpenSSH client (included in macOS), `ssh` in PATH.

### Linux

**OpenSSH client** (if not installed):

```bash
sudo apt install openssh-client      # Debian / Ubuntu
sudo dnf install openssh-clients     # Fedora
```

**Homebrew** (optional):

```bash
brew tap khamdokhov/sshelf
brew trust khamdokhov/sshelf
brew install sshelf
```

Homebrew 6.0+ requires trusting third-party taps before install. See [Tap Trust](https://docs.brew.sh/Tap-Trust).

**From source** (Go 1.21+):

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
go build -o sshelf .
mv sshelf ~/go/bin/   # or /usr/local/bin
```

**Requirements:** OpenSSH client, `ssh` in PATH.

### Windows

**Requirements:** OpenSSH Client (optional Windows feature), Go 1.21+. Windows Terminal or PowerShell 7 is recommended for the TUI.

Enable OpenSSH Client: Settings → Apps → Optional features → **OpenSSH Client**, or:

```powershell
Add-WindowsCapability -Online -Name OpenSSH.Client~~~~0.0.1.0
```

**From source:**

```powershell
git clone https://github.com/khamdokhov/sshelf.git
cd sshelf
go build -o sshelf.exe .
```

Add the directory containing `sshelf.exe` to PATH. Verify: `sshelf -v`.

Password autofill requires OpenSSH 8.4+ (`ssh -V`). Private keys: `C:\Users\<username>\.ssh\id_ed25519`.

---

## Quick start

Interactive list (no arguments):

```bash
sshelf
```

| Key | Action |
|-----|--------|
| ↑ / ↓, j / k | Move selection |
| Enter | Connect |
| n | New connection |
| e | Edit |
| d | Delete (with confirmation) |
| / | Search |
| q, Ctrl+C | Quit |

Form: Tab / Enter — next field; Shift+Tab — previous; Esc — cancel.

Connection with a **shortcut** (no UI):

```bash
sshelf prod
```

Version: `sshelf -v` or `sshelf --version`

---

## Config file

| OS | Path |
|----|------|
| macOS / Linux | `~/.config/sshelf/connections.json` |
| Windows | `%AppData%\sshelf\connections.json` |

The directory is created on first save. The file may be edited manually, backed up, or symlinked into a synced folder.

### Fields

| Field | Required | Description |
|-------|----------|-------------|
| `id` | auto | Assigned by the UI; leave unchanged when editing by hand |
| `name` | yes | Display name |
| `host` | yes | Hostname or IP |
| `user` | yes | SSH username |
| `port` | no | SSH port (default 22) |
| `identity_file` | no | Private key path (`~/.ssh/id_ed25519` or `C:\Users\...\id_ed25519`) |
| `password` | no | SSH password (auto-filled on prompt; Windows: OpenSSH 8.4+) |
| `shortcut` | no | CLI alias: `sshelf <shortcut>` |
| `description` | no | Note |

Example:

```json
{
  "version": "1",
  "connections": [
    {
      "id": "a3f2c1d0",
      "name": "prod",
      "user": "ubuntu",
      "host": "192.168.1.10",
      "port": 22,
      "identity_file": "~/.ssh/id_rsa",
      "password": "",
      "description": "Production server",
      "shortcut": "prod"
    }
  ]
}
```

---

## Sync between machines

Copy or sync the config file (paths above) via git, cloud storage, etc., or symlink it into the expected location.

---

## License

MIT
