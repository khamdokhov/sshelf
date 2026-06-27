# sshelf

Терминальный интерфейс для управления SSH-подключениями. Серверы настраиваются один раз; далее подключение выполняется из списка или по shortcut.

[GitHub](https://github.com/khamdokhov/sshelf)

---

## Установка

### macOS

**Homebrew:**

```bash
brew tap khamdokhov/sshelf
brew trust khamdokhov/sshelf
brew install sshelf
```

Homebrew 6.0+ требует явного trust для сторонних tap. Подробнее: [Tap Trust](https://docs.brew.sh/Tap-Trust).

**Из исходников** (Go 1.21+):

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
go build -o sshelf .
mv sshelf /usr/local/bin/   # или ~/go/bin
```

**Требования:** клиент OpenSSH (в macOS по умолчанию), `ssh` в PATH.

### Linux

**Клиент OpenSSH** (если не установлен):

```bash
sudo apt install openssh-client      # Debian / Ubuntu
sudo dnf install openssh-clients     # Fedora
```

**Homebrew** (опционально):

```bash
brew tap khamdokhov/sshelf
brew trust khamdokhov/sshelf
brew install sshelf
```

Homebrew 6.0+ требует явного trust для сторонних tap. Подробнее: [Tap Trust](https://docs.brew.sh/Tap-Trust).

**Из исходников** (Go 1.21+):

```bash
git clone https://github.com/khamdokhov/sshelf.git && cd sshelf
go build -o sshelf .
mv sshelf ~/go/bin/   # или /usr/local/bin
```

**Требования:** клиент OpenSSH, `ssh` в PATH.

### Windows

**Требования:** компонент OpenSSH Client, Go 1.21+. Для TUI рекомендуется Windows Terminal или PowerShell 7.

Включение OpenSSH Client: Параметры → Приложения → Дополнительные компоненты → **OpenSSH Client**, либо:

```powershell
Add-WindowsCapability -Online -Name OpenSSH.Client~~~~0.0.1.0
```

**Сборка из исходников:**

```powershell
git clone https://github.com/khamdokhov/sshelf.git
cd sshelf
go build -o sshelf.exe .
```

Каталог с `sshelf.exe` необходимо добавить в PATH. Проверка: `sshelf -v`.

Автоподстановка пароля: OpenSSH 8.4+ (`ssh -V`). Путь к ключу: `C:\Users\<имя>\.ssh\id_ed25519`.

---

## Быстрый старт

Интерактивный список (без аргументов):

```bash
sshelf
```

| Клавиша | Действие |
|---------|----------|
| ↑ / ↓, j / k | Перемещение |
| Enter | Подключение |
| n | Новое подключение |
| e | Редактирование |
| d | Удаление (с подтверждением) |
| / | Поиск |
| q, Ctrl+C | Выход |

Форма: Tab / Enter — следующее поле; Shift+Tab — предыдущее; Esc — отмена.

Подключение по **shortcut** (без интерфейса):

```bash
sshelf prod
```

Версия: `sshelf -v` или `sshelf --version`

---

## Файл конфигурации

| ОС | Путь |
|----|------|
| macOS / Linux | `~/.config/sshelf/connections.json` |
| Windows | `%AppData%\sshelf\connections.json` |

Каталог создаётся при первом сохранении. Файл можно редактировать вручную, резервировать или подключить симлинком к синхронизируемой папке.

### Поля

| Поле | Обязательное | Описание |
|------|--------------|----------|
| `id` | автоматически | Назначается UI; при ручном редактировании не изменять |
| `name` | да | Название в списке |
| `host` | да | Хост или IP |
| `user` | да | Пользователь SSH |
| `port` | нет | Порт (по умолчанию 22) |
| `identity_file` | нет | Путь к ключу (`~/.ssh/id_ed25519` или `C:\Users\...\id_ed25519`) |
| `password` | нет | Пароль SSH (подставляется автоматически; Windows: OpenSSH 8.4+) |
| `shortcut` | нет | Алиас для `sshelf <shortcut>` |
| `description` | нет | Заметка |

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

Достаточно скопировать или синхронизировать файл конфигурации (пути выше) через git, облако и т.п., либо разместить симлинк в ожидаемом каталоге.

---

## Лицензия

MIT
