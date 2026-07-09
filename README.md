# rapuncell

TUI-диагност и аккуратный fixer для macOS-приложений, которые не запускаются из-за quarantine, Gatekeeper, подписи или App Translocation.

![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go)
![macOS](https://img.shields.io/badge/macOS-13%2B-black?logo=apple)
![License](https://img.shields.io/badge/license-MIT-green)

## Что делает

- Сканирует `/Applications` и `~/Applications` на наличие `.app`-бандлов
- Диагностирует проблемы: карантин, Gatekeeper, битая подпись, App Translocation
- **Surgical** снятие карантина: удаляет только `com.apple.quarantine`, не трогая остальные xattrs
- Per-file tolerance: ошибка прав на одном вложенном файле (например, SIP) не валит весь фикс
- Advanced repair по явному подтверждению: ad-hoc signing unsigned apps, замена подписи, chmod repair
- CLI advanced flags: `--allow-adhoc-sign`, `--replace-signature`, `--gatekeeper-allow`, `--allow-permissions`
- Интерактивный TUI с фильтрацией, чекбоксами, batch-операциями
- ASCII-логотип на splash-экране и help-экран по `?`

## Safety model

Диагностика read-only: `rapuncell` не меняет `.app` во время scan/inspect.

Safe fix по умолчанию снимает только `com.apple.quarantine` и не очищает остальные xattrs. Рискованные действия доступны только через `x` в TUI или явные CLI-флаги:

- `--allow-adhoc-sign` — ad-hoc sign для unsigned apps
- `--replace-signature` — замена существующей подписи ad-hoc подписью
- `--gatekeeper-allow` — добавление в Gatekeeper allow-list
- `--allow-permissions` — recursive permission repair внутри `.app`

## Установка

После первого публичного релиза будут доступны GitHub Releases и install script.

```bash
# Go install
go install github.com/DmitriyKurilenko/rapuncell/cmd/rapuncell@latest

# Или клонировать и собрать
git clone https://github.com/DmitriyKurilenko/rapuncell
cd rapuncell
go build -o rapuncell ./cmd/rapuncell
sudo mv rapuncell /usr/local/bin/
```

## Использование

```bash
rapuncell                    # TUI (основной режим)
rapuncell --json             # диагностика в JSON
rapuncell --fix-all          # безопасные исправления без TUI
rapuncell --fix-all --allow-adhoc-sign  # ad-hoc подписать unsigned apps
rapuncell --fix-all --replace-signature # advanced: заменить подпись ad-hoc
rapuncell --fix-all --gatekeeper-allow  # advanced: добавить в Gatekeeper allow-list
rapuncell --fix-all --allow-permissions # advanced: recursive chmod repair
rapuncell --scan-dir /path   # сканировать конкретную папку
```

## Клавиши TUI

- `↑`/`↓` — перемещение по списку
- `Space` — выделить приложение
- `a` — выделить/снять выделение со всех видимых
- `/` — фильтр по имени или Bundle ID
- `Enter` — детальный экран
- `f` — safe fix выбранных
- `x` — advanced repair выбранных
- `r` — полный rescan
- `?` — help-экран
- `q` — выход

## Лицензия

MIT
