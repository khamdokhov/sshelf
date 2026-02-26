# sshelf 🗂️

> A beautiful terminal UI for managing SSH connections. Store, organize, and connect — without remembering a single hostname.

---

## What is sshelf?

`sshelf` is an open-source CLI utility for macOS and Linux that lets you manage SSH connections through a clean, keyboard-driven terminal interface. Instead of remembering IPs, usernames, ports, and key paths — you just open sshelf, pick your server, and connect.

No config files to hand-edit. No aliases to maintain. Just a shelf where your connections live.

---

## Usage

**Open the interactive UI:**
```bash
sshelf
```

**Connect instantly by shortcut:**
```bash
sshelf prod
sshelf db-staging
```

---

## Interface

```
╭─────────────────────────────────────────────────╮
│  sshelf  🗂️   your connections, always at hand   │
╰─────────────────────────────────────────────────╯

  NAME              HOST              USER       PORT   SHORTCUT   DESCRIPTION
  ──────────────────────────────────────────────────────────────────────────────
▶ prod              192.168.1.10      ubuntu     22     prod       Production server
  staging           192.168.1.20      ubuntu     22     stage      Staging environment
  db-backup         10.0.0.5          root       2222   db         Offsite DB backup
  home-nas          192.168.0.100     admin      22     —          Home NAS


  [enter] connect   [n] new   [e] edit   [d] delete   [/] search   [q] quit
```

Navigate with arrow keys. Filter by pressing `/`. All keyboard-driven.

---

## How shortcuts work

When creating or editing a connection, you can fill in the `shortcut` field — a short alias like `prod`, `db`, or `home`.

After that, instead of opening the UI and browsing for the server, just type in the terminal:

```bash
sshelf prod
```

sshelf finds the connection with that shortcut and launches SSH immediately — no interface, no extra steps. This is the main way to use the tool in daily work.

If no shortcut is set — the connection is still available through the interactive list, just without the quick terminal call.

---

## Features

- **Instant connect** — `sshelf <shortcut>` connects immediately, no UI needed
- **Interactive TUI** — browse and manage connections with arrow keys
- **Shortcuts** — assign a short alias to any connection
- **SSH key support** — store path to identity file per connection
- **Portable config** — a single JSON file you can sync across devices via iCloud, Dropbox, or git
- **Search** — fuzzy filter through connections in the UI
- **Zero dependencies** — single binary, no runtime required

---

## Config

Config lives at `~/.config/sshelf/connections.json`. Edit it by hand, sync it between machines, or keep it in a private repo.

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
      "description": "Production server",
      "shortcut": "prod"
    }
  ]
}
```

---

## License

MIT