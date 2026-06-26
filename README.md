# sshelf

A small terminal UI to manage SSH connections. Add servers once, then connect with a couple of keystrokes — no need to remember hostnames, users, or key paths.

[GitHub](https://github.com/khamdokhov/sshelf) · [GitVerse](https://gitverse.ru/khamdokhov/sshelf)

---

## Install

### macOS

**Homebrew (recommended):**

```bash
brew tap khamdokhov/sshelf
brew install sshelf
sshelf -v
```

**From source (Go 1.21+):**

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
# or: git clone https://gitverse.ru/khamdokhov/sshelf.git && cd sshelf

go build -o sshelf .
mv sshelf /usr/local/bin/   # or ~/go/bin
```

macOS includes `ssh` by default. Check with `which ssh`.

### Linux

**1. OpenSSH client** (if `ssh` is missing):

```bash
# Debian / Ubuntu
sudo apt install openssh-client

# Fedora
sudo dnf install openssh-clients
```

**2. Homebrew** (optional, if you use Homebrew on Linux):

```bash
brew tap khamdokhov/sshelf
brew install sshelf
```

**3. From source (Go 1.21+):**

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
# or: git clone https://gitverse.ru/khamdokhov/sshelf.git && cd sshelf

go build -o sshelf .
mv sshelf ~/go/bin/   # or /usr/local/bin
```

### Windows

**1. Terminal:** use [Windows Terminal](https://aka.ms/terminal) or PowerShell 7 — the TUI works best there (not plain `cmd.exe`).

**2. OpenSSH Client** (required — sshelf runs the system `ssh`):

- Settings → Apps → Optional features → Add a feature → **OpenSSH Client**
- or PowerShell (Admin):

```powershell
Add-WindowsCapability -Online -Name OpenSSH.Client~~~~0.0.1.0
```

Check: `ssh -V` — password autofill needs **OpenSSH 8.4+**.

**3. Go:** install from [go.dev/dl](https://go.dev/dl/), then `go version`.

**4. Build:**

```powershell
git clone https://github.com/khamdokhov/sshelf.git
cd sshelf
go build -o sshelf.exe .
```

**5. PATH:** move `sshelf.exe` to a folder in your PATH, or add the project folder to User PATH (Settings → System → About → Advanced system settings → Environment variables).

**6. Verify:**

```powershell
sshelf -v
sshelf
```

**SSH keys on Windows:** use paths like `C:\Users\YourName\.ssh\id_ed25519` in the connection form or JSON.

### Platform overview

| | macOS | Linux | Windows |
|---|-------|-------|---------|
| Install | Homebrew / source | source / Homebrew | source only |
| TUI | yes | yes | yes (Windows Terminal) |
| Password autofill | yes | yes | yes (OpenSSH 8.4+) |
| Config | `~/.config/sshelf/` | `~/.config/sshelf/` | `%AppData%\sshelf\` |

**Version:**

```bash
sshelf -v
# or
sshelf --version
```

---

## Quick start

Run with no arguments to open the interactive list:

```bash
sshelf
```

- **↑ / ↓ or j / k** — move
- **Enter** — connect to the selected server
- **n** — add a new connection
- **e** — edit the selected connection
- **d** — delete the selected connection (with confirmation)
- **/** — search/filter by name, host, user, shortcut, or description
- **q** or **Ctrl+C** — quit

In the **add/edit form**: Tab or Enter = next field, Shift+Tab = previous field, Esc = cancel.

If you set a **shortcut** when creating or editing a connection, you can connect without opening the UI:

```bash
sshelf prod
sshelf db
```

---

## Where the config file lives

All connections are stored in a single JSON file. The program creates the directory the first time you save a connection (e.g. after adding one with **n**).

| OS      | Path |
|---------|------|
| macOS / Linux | `~/.config/sshelf/connections.json` |
| Windows | `%AppData%\sshelf\connections.json` |

You can edit this file by hand, back it up, or put it in Dropbox/iCloud/git and symlink it into the path above.

---

## Config file format

The file has a `version` and a `connections` array. Each connection can have:

| Field | Required | Description |
|-------|----------|-------------|
| `id` | auto | Set automatically when you add from the UI; include when editing by hand. |
| `name` | yes | Display name in the list. |
| `host` | yes | Hostname or IP. |
| `user` | yes | SSH username. |
| `port` | no | SSH port (default 22). |
| `identity_file` | no | Path to private key (e.g. `~/.ssh/id_ed25519` on macOS/Linux, `C:\Users\you\.ssh\id_ed25519` on Windows). |
| `password` | no | SSH password (fed automatically when ssh prompts; works on all platforms; Windows requires OpenSSH Client 8.4+). |
| `shortcut` | no | Alias for `sshelf <shortcut>` (e.g. `prod`, `db`). |
| `description` | no | Optional note. |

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

The config is one file. To use the same connections on several computers:

- Copy `~/.config/sshelf/connections.json` on macOS/Linux, or `%AppData%\sshelf\connections.json` on Windows (or sync the whole config folder) via your usual backup/sync (git, Dropbox, iCloud, etc.), or
- Create a symlink from the config file to a file inside your synced folder.

---

## Requirements

- **To run:** `ssh` in your PATH (OpenSSH client). On Windows, enable the OpenSSH Client optional feature.
- **Terminal:** any modern terminal; on Windows use Windows Terminal or PowerShell 7.
- **To build:** Go 1.21+.

---

## License

MIT
