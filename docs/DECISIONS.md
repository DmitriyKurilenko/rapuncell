# Архитектурные решения

## Стек

- **Язык**: Go 1.23+
- **TUI**: `charmbracelet/bubbletea` + `charmbracelet/bubbles` (textinput) + `charmbracelet/lipgloss` (styles)
- **Параллелизм**: `golang.org/x/sync/errgroup`
- **macOS**: родные утилиты — `xattr`, `spctl`, `codesign`, `plutil`, `file`, `otool`, `ditto`, `chmod`

## Структура backend

```
cmd/rapuncell/     — CLI: флаги, запуск TUI или batch-режима
internal/
  model/           — структуры App, Status, Issue, Diagnostics, FixResult
  scanner/         — рекурсивный сбор .app из указанных директорий
  inspector/       — диагностика (xattr, spctl, codesign, plutil, file, otool)
  fixer/           — исправления (xattr -cr, ditto; рискованные codesign/chmod только explicit opt-in)
  tui/             — BubbleTea модель, рендеринг, клавиатура, стили
```

## API

Публичного API нет — это CLI/TUI-утилита. Внутренние пакеты общаются через общие структуры `model`.

## Асинхронность

- Инспекция `.app` — последовательная (зависит от системных вызовов, параллелить рискованно)
- Фикс — параллельный через `errgroup` (независимые операции над разными .app)

## Локализация

Интерфейс на английском. Release notes — на русском.

## Инвариант: диагностика — read-only

**Диагностическая фаза (inspector) НИКОГДА не модифицирует `.app`-бандл.** Все проверки — только чтение. Любая мутация допустима только в fixer-фазе и только по явному запросу пользователя.

## Инвариант: безопасный fixer по умолчанию

`FixApp` / `FixApps` используют безопасную политику по умолчанию:

- ad-hoc переподпись (`codesign --force --deep --sign -`) выключена, потому что заменяет доверенную подпись разработчика
- ad-hoc signing unsigned apps включается только через `--allow-adhoc-sign` или TUI Advanced Repair
- замена существующей подписи включается только через `--replace-signature` или TUI Advanced Repair
- Gatekeeper allow-list включается только через `--gatekeeper-allow`
- recursive `chmod` выключен и выполняется только при явном `AllowPermissionsRepair`; TUI Advanced Repair включает принудительный permission repair для выбранных apps
- `--fix-all` не включает рискованные операции без отдельных флагов (`--allow-adhoc-sign`, `--replace-signature`, `--gatekeeper-allow`, `--allow-permissions`)
- пропущенные по политике действия попадают в `FixResult.skipped`, а не маскируются под успех

## Инвариант: surgical xattr removal

`RemoveQuarantine` использует `xattr -d com.apple.quarantine` (surgical) вместо legacy `xattr -cr`:

- `xattr -cr` очищает ВСЕ extended attributes бандла. Это необратимо стирает метаданные, которые пользователь явно не просил трогать (например, `com.apple.provenance` от Xcode, `com.apple.lastuseddate#PS`, `com.apple.metadata:kMDItem*`).
- `xattr -d com.apple.quarantine` удаляет ровно один атрибут — тот, который блокирует запуск.
- Per-file tolerance: ошибка `EPERM` на одном вложенном файле (например, SIP-protected dylib) логируется в `SkippedPaths` и обход продолжается. Bundle-root failure — единственная терминальная ошибка.
- Source-level test `TestFixerDoesNotClearAllXattrs` запрещает возврат к `xattr -cr`.

## Инвариант: scan только по явному запросу

`updateResults` больше **не** триггерит rescan на Enter/Esc. Возврат на main screen идёт через `returnToMain`, который:

- переинспектирует только те `.app`, для которых `FixResult.Fixed` непустой (`makeReinspectCmds`);
- оставляет остальные диагностики как есть — пользователь явно жмёт `r` для полного рескана.

Это убирает фрустрирующее поведение, при котором фикс одного приложения приводил к повторному сканированию `/Applications` (~несколько секунд) каждый раз.

## Инвариант: re-inspection завершается корректно

Состояние реинспекции отделено от начального скана. `m.inspectionTotal` хранит количество запланированных команд; `m.inspected` инкрементируется на каждый `appInspectedMsg`. Условие завершения — `m.inspected >= m.inspectionTotal`, а **не** `>= len(m.apps)`. Раньше при одном изменённом app из 50 условие никогда не срабатывало, флаг `inspecting` висел вечно, прогресс-бар показывал `1/50 inspecting apps` и UI не отражал обновлённый статус.

`returnToMain` отдельно проверяет `len(cmds) == 0` и сразу переходит на main без реинспекции, когда ни один app фактически не изменился (например, всё пропущено политикой безопасности). Это устраняет бесполезный «wait 0/N» на экране.

## Инвариант: явный progress indicator при долгих операциях

Любая фоновая операция (initial inspection, fix, re-inspection) показывает:
- spinner (10-кадровый braille, обновление 8 раз/сек через `tea.Tick(125ms)`);
- прогресс-бар `X/N (P%)`;
- подпись текущей фазы (`phase: scan|fix|reinspect`).

Spinner запускается через `tickSpinner()` в `tea.Batch` со стартовой командой и самоподдерживается через `spinnerTickMsg`, пока `m.inspecting == true`. Снимается автоматически при `progressMsg.done` или `m.inspecting = false`. Без активной операции tick-команда не возвращается — нет лишней нагрузки в idle.

## Инвариант: ASCII-логотип rapuncell

Логотип встроен как plain-ASCII-арт из `internal/tui/logo.txt` через `//go:embed` (не PNG → не требует truecolor, не зависит от ширины терминала для рендеринга, читается на любом терминале). Используется:

- **splash-экран** (`screenProgress` при initial scan) — на терминалах ≥ 96 cols показывается над прогресс-панелью, отцентрированный.
- **help-экран** (`?`) — в шапке, обрезается до 72 cols через `RenderLogo(72)`.

`RenderLogo(maxWidth)` — единственная публичная функция рендеринга: если логотип помещается, возвращает as-is; если нет — обрезает каждую строку до `maxWidth-3` и заменяет хвост на `...`. `CenterLogo(width)` добавляет равномерный отступ слева для центрирования. Источник правды — `internal/tui/logo.txt`; при ребрендинге достаточно заменить файл и пересобрать. Source-level test `TestTuiPackageEmbedsLogoTxtFromInternalTui` ловит ситуацию, когда logo.txt переехал из `internal/tui/` (где `//go:embed` его видит) в другое место.

## Инвариант: визуальная стабильность таблицы

`internal/tui/table.go` рендерит таблицу через `lipgloss.NewStyle().Width(w)` на каждую ячейку. Это даёт:

- гарантированную визуальную ширину колонки вне зависимости от содержимого (Unicode, ANSI-codes, иконки);
- одинаковую ширину header/divider/rows (regression test `TestRenderAppTableColumnsStayAlignedWithUnicode`);
- удалена колонка `BUNDLE` — Bundle ID перенесён в detail-экран.

## Безопасность

- глобальное отключение Gatekeeper (`spctl --master-disable`) не реализовано в утилите
- Перед `chmod` проверяется, что путь — внутри `.app`-бандла
- Перед любой мутирующей операцией проверяется, что путь указывает на `.app`-директорию с `Contents`
- Мутирующие системные команды возвращают stderr/stdout в ошибке для диагностики
- Нет сетевых вызовов — только локальные macOS-утилиты
- TUI package не вызывает `xattr`/`codesign`/`spctl`/`chmod`/`ditto`/`plutil` напрямую — только через `internal/fixer` (test: `TestTuiPackageDoesNotInvokeMutatingCommands`)

## Решение: Docker-валидация не применима

Проект — macOS-native tool, работает только с локальной файловой системой и системными вызовами.
Валидация: `go vet ./... && go test ./...`

## Решение: первый публичный релиз через GitHub Releases

Первый open-source релиз публикуется через GitHub Actions workflow `Release`, без обязательной зависимости от Homebrew tap:

- tag format: `vX.Y.Z`;
- release assets: `rapuncell_X.Y.Z_darwin_arm64.tar.gz`, `rapuncell_X.Y.Z_darwin_amd64.tar.gz`, `checksums.txt`;
- installer `scripts/install.sh` использует tag для URL, но имя архива строит без префикса `v`;
- `make validate` включает `go vet`, `go test` и `go build`.

Homebrew tap остаётся отдельным publishing-шагом, потому что требует отдельного репозитория и токена. `.goreleaser.yml` сохранён как заготовка для этого сценария.

## Решение: public URL не выводится из module path

GitHub owner/repo для README install-команд и `origin` должен браться из фактической настройки GitHub/VS Code или `git remote`, а не выводиться молча из `go.mod`.

До создания публичного репозитория README не показывает `raw.githubusercontent.com/.../install.sh` как готовую команду. `docs/PUBLISHING.md` использует `<owner>/<repo>` placeholders там, где URL зависит от ещё не подтверждённого репозитория.

## Решение: GitHub owner из VS Code

Для текущего workspace VS Code хранит GitHub/Copilot account label `DmitriyKurilenko`. До появления `git remote origin` это считается источником owner для module path и публикационных ссылок:

- module path: `github.com/DmitriyKurilenko/rapuncell`;
- default install repo in `scripts/install.sh`: `DmitriyKurilenko/rapuncell`;
- Homebrew tap placeholder/config: `DmitriyKurilenko/homebrew-tap`.

## Решение: простая страница проекта через GitHub Pages

Публичная страница проекта хранится в `site/` как статический HTML/CSS без npm/build step. Страница намеренно factual: без выдуманных UI-превью, маркетинговых блоков и визуальных claims, которых нет в продукте. Текст страницы должен следовать README, а не вводить отдельные формулировки продукта.

Публикация идёт отдельным workflow `.github/workflows/pages.yml` через официальный GitHub Pages artifact/deploy flow:

- source: `site/`;
- trigger: любой push в `main`;
- ручной запуск: `workflow_dispatch`;
- expected public URL: `https://dmitriykurilenko.github.io/rapuncell/`.

Release workflow остаётся независимым и не зависит от Pages.
