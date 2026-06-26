# sshelf

A small terminal UI to manage SSH connections. Add servers once, then connect with a couple of keystrokes — no need to remember hostnames, users, or key paths.

[GitHub](https://github.com/khamdokhov/sshelf) · [GitVerse](https://gitverse.ru/khamdokhov/sshelf)

---

## Install

**Homebrew (recommended):**
```bash
brew tap khamdokhov/sshelf
brew install sshelf
```

**From source (need Go 1.21+):**
```bash
# GitVerse
git clone https://gitverse.ru/khamdokhov/sshelf.git && cd sshelf

# or GitHub
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf

go build -o sshelf .
mv sshelf /usr/local/bin/   # or ~/go/bin, or any dir in your PATH
```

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
| `identity_file` | no | Path to private key (e.g. `~/.ssh/id_rsa`). |
| `password` | no | SSH password (fed automatically when ssh prompts; no external tools). |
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

- Copy `~/.config/sshelf/connections.json` (or sync the whole `~/.config/sshelf` folder) via your usual backup/sync (git, Dropbox, iCloud, etc.), or
- Create a symlink from `~/.config/sshelf/connections.json` to the file inside your synced folder.

---

## Requirements

- **To run:** SSH in your PATH (the tool runs `ssh` under the hood).
- **To build:** Go 1.21+.

---

## License

MIT
