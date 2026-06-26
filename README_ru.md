# sshelf

Небольшой терминальный интерфейс для управления SSH-подключениями. Один раз добавляешь сервера — дальше подключаешься парой нажатий, без запоминания хостов, юзеров и путей к ключам.

[GitHub](https://github.com/khamdokhov/sshelf) · [GitVerse](https://gitverse.ru/khamdokhov/sshelf)

---

## Установка

### macOS

**Homebrew (рекомендуется):**

```bash
brew tap khamdokhov/sshelf
brew install sshelf
sshelf -v
```

**Из исходников (Go 1.21+):**

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
# или: git clone https://gitverse.ru/khamdokhov/sshelf.git && cd sshelf

go build -o sshelf .
mv sshelf /usr/local/bin/   # или ~/go/bin
```

На macOS `ssh` уже есть. Проверка: `which ssh`.

### Linux

**1. OpenSSH client** (если нет `ssh`):

```bash
# Debian / Ubuntu
sudo apt install openssh-client

# Fedora
sudo dnf install openssh-clients
```

**2. Homebrew** (опционально, если brew установлен):

```bash
brew tap khamdokhov/sshelf
brew install sshelf
```

**3. Из исходников (Go 1.21+):**

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
# или: git clone https://gitverse.ru/khamdokhov/sshelf.git && cd sshelf

go build -o sshelf .
mv sshelf ~/go/bin/   # или /usr/local/bin
```

### Windows

**1. Терминал:** [Windows Terminal](https://aka.ms/terminal) или PowerShell 7 — TUI лучше работает там (не в обычном `cmd.exe`).

**2. OpenSSH Client** (обязательно — sshelf запускает системный `ssh`):

- Параметры → Приложения → Дополнительные компоненты → Добавить → **OpenSSH Client**
- или PowerShell (Admin):

```powershell
Add-WindowsCapability -Online -Name OpenSSH.Client~~~~0.0.1.0
```

Проверка: `ssh -V` — для автоподстановки пароля нужен **OpenSSH 8.4+**.

**3. Go:** установить с [go.dev/dl](https://go.dev/dl/), затем `go version`.

**4. Сборка:**

```powershell
git clone https://github.com/khamdokhov/sshelf.git
cd sshelf
go build -o sshelf.exe .
```

**5. PATH:** положить `sshelf.exe` в каталог из PATH или добавить папку проекта в переменные среды пользователя.

**6. Проверка:**

```powershell
sshelf -v
sshelf
```

**Ключи на Windows:** в форме или JSON указывай путь вида `C:\Users\Имя\.ssh\id_ed25519`.

### Платформы

| | macOS | Linux | Windows |
|---|-------|-------|---------|
| Установка | Homebrew / source | source / Homebrew | только source |
| TUI | да | да | да (Windows Terminal) |
| Автоподстановка пароля | да | да | да (OpenSSH 8.4+) |
| Конфиг | `~/.config/sshelf/` | `~/.config/sshelf/` | `%AppData%\sshelf\` |

**Версия:**

```bash
sshelf -v
# или
sshelf --version
```

---

## Быстрый старт

Запуск без аргументов открывает интерактивный список:

```bash
sshelf
```

- **↑ / ↓ или j / k** — перемещение по списку
- **Enter** — подключиться к выбранному серверу
- **n** — новое подключение
- **e** — редактировать выбранное
- **d** — удалить выбранное (с подтверждением)
- **/** — поиск по имени, хосту, юзеру, шорткату или описанию
- **q** или **Ctrl+C** — выход

В **форме добавления/редактирования**: Tab или Enter = следующее поле, Shift+Tab = предыдущее, Esc = отмена.

Если при создании или редактировании указать **shortcut**, можно подключаться без открытия интерфейса:

```bash
sshelf prod
sshelf db
```

---

## Где лежит конфиг

Все подключения хранятся в одном JSON-файле. Каталог создаётся при первом сохранении (например, после добавления подключения через **n**).

| ОС      | Путь |
|---------|------|
| macOS / Linux | `~/.config/sshelf/connections.json` |
| Windows | `%AppData%\sshelf\connections.json` |

Файл можно править вручную, бэкапить или положить в Dropbox/iCloud/git и сделать симлинк по указанному пути.

---

## Формат конфига

В файле есть поле `version` и массив `connections`. У каждого подключения могут быть поля:

| Поле | Обязательное | Описание |
|------|--------------|----------|
| `id` | автоматически | Задаётся при добавлении из UI; при ручном редактировании лучше не трогать. |
| `name` | да | Название в списке. |
| `host` | да | Хост или IP. |
| `user` | да | Пользователь SSH. |
| `port` | нет | Порт SSH (по умолчанию 22). |
| `identity_file` | нет | Путь к ключу (например `~/.ssh/id_ed25519` на macOS/Linux, `C:\Users\you\.ssh\id_ed25519` на Windows). |
| `password` | нет | Пароль SSH (подставляется автоматически; на всех платформах; на Windows нужен OpenSSH Client 8.4+). |
| `shortcut` | нет | Короткое имя для вызова `sshelf <shortcut>` (например `prod`, `db`). |
| `description` | нет | Заметка. |

Пример:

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
      "description": "Продакшн-сервер",
      "shortcut": "prod"
    }
  ]
}
```

---

## Синхронизация между машинами

Конфиг — один файл. Чтобы использовать одни и те же подключения на нескольких компьютерах:

- Копируй или синхронизируй `~/.config/sshelf/connections.json` на macOS/Linux или `%AppData%\sshelf\connections.json` на Windows (или весь каталог конфига) через git, Dropbox, iCloud и т.п., или
- Сделай симлинк из файла конфига на файл в синхронизируемой папке.

---

## Требования

- **Для запуска:** `ssh` в PATH (клиент OpenSSH). На Windows включи компонент OpenSSH Client.
- **Терминал:** любой современный терминал; на Windows — Windows Terminal или PowerShell 7.
- **Для сборки:** Go 1.21+.

---

## Лицензия

MIT
