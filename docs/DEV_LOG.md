# Dev Log

## 2026-07-10 (landing page)
- **Что сделано:** Добавлена простая статическая страница проекта для GitHub Pages. Текст страницы синхронизирован с README: intro, Why, What It Does, Safety, Install, Usage, TUI Keys и Notes. Первый вариант с выдуманным UI-превью удалён как не соответствующий реальному продукту.
- **Файлы:** `site/index.html`, `site/styles.css`, `.github/workflows/pages.yml`, `docs/TASK_STATE.md`, `docs/DECISIONS.md`, `docs/DEV_LOG.md`, `docs/RELEASE_NOTES.md`.
- **Валидация:** `git diff --check` OK; HTML parse через `html.parser` OK; `go vet ./...` OK; `go test ./... -count=1 -timeout 30s` OK; `go build ./...` OK с sandbox warning про stat cache в `~/go/pkg/mod/cache/download/github.com/!dmitriy!kurilenko/rapuncell`; manual TUI smoke на `/private/tmp/rapuncell-empty-smoke` OK в PTY. Локальный HTTP-сервер и Playwright screenshot не выполнены: сервер был отклонён approval, `node_repl` вернул sandbox-state error.
- **Риски:** GitHub Pages нужно включить в настройках репозитория с source `GitHub Actions`, если это ещё не сделано.

## 2026-07-10 (README copy)
- **Что сделано:** README переписан с машинного feature-list на нормальное описание продукта: зачем нужен `rapuncell`, что он делает, где безопасный режим, когда нужен advanced repair. Обновлён Homebrew/Goreleaser description.
- **Файлы:** `README.md`, `.goreleaser.yml`, `docs/DEV_LOG.md`.
- **Валидация:** `go vet ./...` OK, `go test ./... -count=1 -timeout 30s` OK, `go build ./...` OK с sandbox warning про stat cache в `~/go/pkg/mod/cache/download/github.com/!dmitriy!kurilenko/rapuncell`; `bash -n scripts/install.sh` OK.

## 2026-07-10 (publishing URL correction)
- **Что сделано:** Убрана готовая `raw.githubusercontent.com/.../install.sh` команда из README до фактического создания public repo. `docs/PUBLISHING.md` переведён на `<owner>/<repo>` placeholders и явно требует подтвердить GitHub owner/repo из VS Code/GitHub setup или `git remote`.
- **Контекст:** В рабочем дереве `.vscode` пустой, `git remote` не настроен. Точный VS Code workspace storage для проекта: `workspaceStorage/ad74b7914ce11bad5055cba206cd42e8`; в нём GitHub/Copilot account label — `DmitriyKurilenko`.
- **Исправление owner:** все публикационные и Go module references переведены с неподтверждённого `hvosdt/rapuncell` на `DmitriyKurilenko/rapuncell`; Homebrew tap config — на `DmitriyKurilenko/homebrew-tap`.
- **Файлы:** `go.mod`, `cmd/rapuncell/main.go`, `internal/**/*.go`, `.goreleaser.yml`, `scripts/install.sh`, `README.md`, `docs/PUBLISHING.md`, `docs/TODO.md`, `docs/DECISIONS.md`, `docs/DEV_LOG.md`.
- **Валидация:** `go vet ./...` OK, `go test ./... -count=1 -timeout 30s` OK, `go build ./...` OK с sandbox warning про stat cache в `~/go/pkg/mod/cache/download/github.com/!dmitriy!kurilenko/rapuncell`; `bash -n scripts/install.sh` OK; `go run ./cmd/rapuncell --version` → `rapuncell 0.2.0`.

## 2026-07-10 (github publication)
- **Что сделано:** Создан публичный GitHub repository `DmitriyKurilenko/rapuncell`; `main` запушен на `origin`; создан и запушен tag `v0.2.0`.
- **Release:** GitHub Actions `Release` workflow опубликовал `v0.2.0` с assets `checksums.txt`, `rapuncell_0.2.0_darwin_amd64.tar.gz`, `rapuncell_0.2.0_darwin_arm64.tar.gz`.
- **Ссылки:** repo — `https://github.com/DmitriyKurilenko/rapuncell`; release — `https://github.com/DmitriyKurilenko/rapuncell/releases/tag/v0.2.0`; run — `https://github.com/DmitriyKurilenko/rapuncell/actions/runs/29077110911`.
- **Дополнительно:** Dependabot автоматически создал PRs после публикации; это ожидаемо из-за `.github/dependabot.yml`.
- **Валидация:** `git push -u origin main` OK; `git push origin v0.2.0` OK; GitHub API подтвердил release assets.

## 2026-07-09 (open-source publishing prep)
- **Что сделано:** Подготовка проекта к публичной публикации на GitHub: добавлены `SECURITY.md`, GitHub issue templates, PR template, Dependabot config и `docs/PUBLISHING.md`.
- **Release:** GitHub Release workflow теперь запускает `make validate`, собирает `darwin/arm64` и `darwin/amd64` tar.gz-архивы, подписывает бинарники ad-hoc и публикует `checksums.txt`. `scripts/install.sh` приведён к этому формату и совместим со штатным macOS Bash.
- **Документация:** README уточняет safety model, install-команду и ASCII-логотип; CONTRIBUTING описывает полный `make validate` и safety requirements.
- **Hygiene:** удалён локальный `.vscode/settings.json` с абсолютными путями пользователя и корневой дубликат `logo.txt`; `.cache/`, `.vscode/` и build-артефакты остаются в `.gitignore`.
- **Версия:** `VERSION.md` и default `cmd/rapuncell --version` синхронизированы с `0.2.0`, потому что release notes уже описывают v0.2.0.
- **Файлы:** `.gitignore`, `.github/workflows/release.yml`, `.github/ISSUE_TEMPLATE/*`, `.github/pull_request_template.md`, `.github/dependabot.yml`, `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `scripts/install.sh`, `Makefile`, `VERSION.md`, `cmd/rapuncell/main.go`, `internal/tui/logo.go`, `internal/tui/model_test.go`, `internal/safety/safety_test.go`, `docs/PUBLISHING.md`, `docs/DECISIONS.md`, `docs/TASK_STATE.md`, `docs/KNOWN_ISSUES.md`, `docs/RELEASE_NOTES.md`, `docs/TODO.md`, `docs/VERSIONING.md`.
- **Валидация:** `go vet ./...` OK, `go test ./... -count=1 -timeout 30s` OK, `go build ./...` OK (с `GOCACHE=/private/tmp/rapuncell-go-cache` из-за sandbox-доступа к `~/Library/Caches/go-build`); manual TUI smoke на `/private/tmp/rapuncell-empty-smoke` OK; `bash -n scripts/install.sh` OK; `go run ./cmd/rapuncell --version` → `rapuncell 0.2.0`; локальная имитация release build создала `rapuncell_0.2.0_darwin_arm64.tar.gz`, `rapuncell_0.2.0_darwin_amd64.tar.gz`, `checksums.txt`.
- **Риски:** Homebrew tap не включён в первый release workflow; его нужно подключать отдельно после создания `DmitriyKurilenko/homebrew-tap` и настройки токена.

## 2026-07-04 (logo)
- **Что сделано:** Логотип rapuncell. Первая попытка (half-block PNG-рендер) была отменена — давала нечитабельный результат. Текущая реализация: ASCII-арт из `internal/tui/logo.txt` через `//go:embed`.
- **Рендерер:** `internal/tui/logo.go` экспортирует `RenderLogo(maxWidth)` (обрезает с `...` если терминал уже) и `CenterLogo(width)` (добавляет отступ слева). `HasEmbeddedLogo()` для проверки на этапе рендеринга.
- **Использование:** splash-экран при initial scan (на ширине ≥ 96 cols) и help-экран по `?` (обрезается до 72 cols).
- **Файлы:** `internal/tui/logo.go` (new), `internal/tui/logo.txt` (new, ASCII-арт), `internal/tui/logo_test.go` (new, 7 тестов), `internal/safety/safety_test.go` (добавлены `TestTuiPackageEmbedsLogoTxtFromInternalTui` и `TestLogoEmbedUsedInCode`), `internal/tui/view.go` (splash + help), `docs/DECISIONS.md`, `docs/TASK_STATE.md`, `docs/KNOWN_ISSUES.md`.
- **Валидация:** `go vet ./...` OK, `go test ./... -count=1 -timeout 30s` OK (49 тестов, +7 logo), `go build ./...` OK, бинарь 5.2 MB.
- **Риски:** На терминалах < 96 cols логотип в splash-экране скрывается (чтобы не было сломанной обрезки). На 80-col терминале логотип в help-экране обрезается до 72 cols — левая часть «RapunCell» остаётся, хвост «Cell» теряется с `...`. Это сознательный trade-off: лучше узнаваемый «Rapun...», чем «....».

## 2026-07-04 (xattr + ui + recheck)
- **Что сделано:** Три задачи из исходного списка, откат логотипа.
  1. **Surgical xattr removal** (без изменений по сравнению с предыдущим релизом): `xattr -d com.apple.quarantine` per-file, EPERM → `Skipped` с путём в `SkippedPaths`.
  2. **TUI flow fix** (расширен): `updateResults` разделяет Enter/Esc (возврат на main с переинспекцией ТОЛЬКО исправленных apps) и `r` (полный rescan). **Критичный баг:** в `appInspectedMsg`-обработчике условие завершения реинспекции было `m.inspected >= len(m.apps)` — для одного изменённого app из 50 счётчик доходил до 1 и зависал; `m.inspecting` оставался `true`, экран не перерисовывался со свежей диагностикой. Добавлено поле `inspectionTotal`, условие теперь `m.inspected >= m.inspectionTotal`. `returnToMain` отдельно обрабатывает `len(cmds) == 0` — сразу выходит на main без реинспекции, если ничего фактически не менялось (например, всё пропущено политикой безопасности).
  3. **Column-based renderer** (без изменений): таблица на `lipgloss.NewStyle().Width(w)` с фиксированными ширинами SEL/STATUS/APP/VER/ISSUES, без BUNDLE.
  4. **Spinner-based progress indicator**: на экранах scan/fix/reinspect теперь 10-кадровый braille-spinner (8 раз/сек) + явный счётчик `X/N (P%)` + метка фазы. Реализовано через `tea.Tick(125ms)` и `spinnerTickMsg`. Самоподдерживается только пока `m.inspecting == true`, чтобы не грузить CPU в idle.
  5. **Откат логотипа**: half-block PNG-рендер из `logo.png` дал визуально нечитабельный результат (тёмный фон и неконтрастные линии). Все связанные файлы удалены: `internal/tui/logo.go`, `logo_test.go`, `logo.png`; реверт `RenderProgressScreen`/`RenderHelpScreen` сигнатур; реверт `viewProgress`/`viewHelp` вызовов; удалён `TestTuiPackageEmbedsLogoOnlyFromInternalTui`. P16 отменена в `TASK_STATE.md`.
- **Файлы:** `internal/tui/model.go`, `internal/tui/model_test.go`, `internal/tui/view.go`, `internal/safety/safety_test.go`, удалены `internal/tui/logo.go`, `internal/tui/logo_test.go`, `internal/tui/logo.png`, `docs/DECISIONS.md`, `docs/TASK_STATE.md`, `docs/DEV_LOG.md`, `docs/KNOWN_ISSUES.md`.
- **Дополнительно:** End-to-end тест `TestUserScenarioFullFlow` гоняет полный flow: pathsMsg → appInspectedMsg → Space → F → Enter → fixer.FixApps (реальный) → progressMsg → Enter → appInspectedMsg → проверка `m.apps[0].Diagnostics.Quarantine.Present == false`. Это страховка от регрессии.
- **Валидация:** `go vet ./...` OK, `go test ./... -count=1 -timeout 30s` OK (40 тестов, +3 spinner/reinspection), `go build ./...` OK, бинарь 5.2 MB.
- **Риски:** Spinner работает через `tea.Tick`, который посылает сообщения даже в alt-screen. В редких случаях тик может накладываться на bubble tea internal events — это считается допустимым, поскольку tick дешёвый.
- **Открытый вопрос:** пользователь сообщил, что safe fix не открывает Telegram. По умолчанию safe fix снимает только quarantine; для unsigned/rejected приложений нужен `x` (Advanced Repair) — ad-hoc sign + spctl. Документировано в `KNOWN_ISSUES.md`. Возможный roadmap: `--open-after-fix` (открывать `open <app>` только для ad-hoc подписанных).

## 2026-07-04 (advanced repair)
- **Что сделано:** Восстановлен смысл fixer-а через controlled Advanced Repair. Safe fix остался безопасным по умолчанию, но advanced mode теперь явно включает ad-hoc signing unsigned apps, замену существующей подписи, recursive permission repair и Gatekeeper allow-list. В TUI добавлена клавиша `x` и отдельный экран подтверждения Advanced Repair.
- **Файлы:** `cmd/rapuncell/main.go`, `internal/fixer/actions.go`, `internal/fixer/fixer.go`, `internal/fixer/fixer_test.go`, `internal/tui/keys.go`, `internal/tui/model.go`, `internal/tui/model_test.go`, `internal/tui/view.go`, `internal/safety/safety_test.go`, `README.md`, `docs/DECISIONS.md`, `docs/TASK_STATE.md`, `docs/KNOWN_ISSUES.md`, `docs/RELEASE_NOTES.md`
- **Дополнительно:** Исправлен TUI bug: после Enter в фильтре cursor теперь маппится на правильный original app, иначе repair мог примениться не к той строке.
- **Валидация:** `go test ./... -count=1 -timeout 30s` OK на промежуточном проходе; полный baseline выполнен после финальных правок.
- **Риски:** Advanced Repair намеренно может заменить подпись приложения; действие доступно только через отдельный TUI confirmation или explicit CLI flags.

## 2026-07-04 (safety audit)
- **Что сделано:** Проведён повторный safety-аудит mutating surfaces. Удалён `scripts/fix-broken-apps.sh`; убраны неиспользуемые dangerous helpers (`spctl --add`, `spctl --master-disable`, `codesign --remove-signature`, LaunchServices reset). Ad-hoc signing теперь не заменяет существующие подписи даже при opt-in; signed + rejected apps возвращаются как `skipped`.
- **Файлы:** `.gitignore`, `cmd/rapuncell/main.go`, `internal/fixer/actions.go`, `internal/fixer/fixer_test.go`, `internal/inspector/gatekeeper.go`, `internal/inspector/inspector_test.go`, `internal/safety/safety_test.go`, `internal/tui/view.go`, `README.md`, `docs/DECISIONS.md`, `docs/TASK_STATE.md`, `docs/KNOWN_ISSUES.md`, `docs/RELEASE_NOTES.md`; удалён `scripts/fix-broken-apps.sh`
- **Дополнительно:** Добавлены source-level safety tests: inspector остаётся read-only, dangerous recovery script не shipped, fixer не содержит global Gatekeeper/signature-removal surfaces. Добавлен regression test, что `CheckPlist` не меняет contents/mtime `Info.plist`.
- **Валидация:** `go vet ./...` OK, `go test ./... -count=1 -timeout 30s` OK, `go build ./...` OK, `go build -o rapuncell ./cmd/rapuncell` OK, TUI smoke на `/private/tmp/rapuncell-ui-smoke` OK.
- **Риски:** `--fix-all` всё ещё может мутировать quarantine xattrs у приложений с quarantine issue; это основная явно запрошенная функция fixer. Существующие подписи не заменяются.

## 2026-07-03 (tui redesign)
- **Что сделано:** Переработан TUI: новая спокойная цветовая схема, dashboard header со сводкой статусов, табличный список приложений с колонками status/app/version/bundle/issues, более информативный detail screen, понятный confirm screen с safe-fix policy, улучшенный results screen с changed/skipped/failed. Фильтр теперь остаётся применённым после Enter; `a` переключает выбор видимых приложений.
- **Файлы:** `internal/tui/styles.go`, `internal/tui/view.go`, `internal/tui/model.go`, `internal/tui/model_test.go`, `docs/TASK_STATE.md`, `docs/DEV_LOG.md`, `docs/RELEASE_NOTES.md`
- **Валидация:** `go test ./... -count=1 -timeout 30s` OK; TUI smoke на временных fake `.app` в `/private/tmp/rapuncell-ui-smoke` OK.
- **Риски:** Визуальная проверка выполнена в 80-column терминале; на очень узких терминалах таблица деградирует в укороченный layout.

## 2026-07-03 (hardening)
- **Что сделано:** Проведён аудит критичных мутаций `.app` и рефактор fixer-политики. `FixApp` / `FixApps` больше не запускают ad-hoc signing по умолчанию; рискованные действия пропускаются с записью в `FixResult.skipped`. Для `--fix-all` добавлены явные флаги `--allow-adhoc-sign` и `--allow-permissions`.
- **Файлы:** `internal/fixer/actions.go`, `internal/fixer/fixer.go`, `internal/fixer/fixer_test.go`, `internal/model/app.go`, `internal/tui/view.go`, `cmd/rapuncell/main.go`, `README.md`, `docs/DECISIONS.md`, `docs/TASK_STATE.md`, `docs/KNOWN_ISSUES.md`, `docs/RELEASE_NOTES.md`
- **Дополнительно:** Убрана shell-команда `bash -c` из permission repair; мутирующие операции валидируют `.app/Contents`; ошибки системных команд теперь включают stderr/stdout; исправлен target path для translocation copy.
- **Валидация:** `go vet ./...` OK, `go test ./... -count=1 -timeout 30s` OK, `go build ./...` OK, manual TUI smoke через `go run ./cmd/rapuncell --scan-dir /private/tmp/rapuncell-empty-smoke` OK
- **Риски:** Реальный fix на повреждённых приложениях не запускался намеренно, чтобы не мутировать пользовательские `.app`; opt-in ad-hoc signing остаётся ограниченным unsigned apps.

## 2026-07-03
- **Что сделано:** Инициализирован проект rapuncell v0.1.0: все фазы 0-7 реализованы.
  - Project skeleton (go.mod, CI, README, LICENSE)
  - Scanner + inspector (quarantine, gatekeeper, codesign, plist, structure, translocation)
  - Fixer (xattr -cr, ad-hoc sign, ditto, chmod, spctl --master-disable)
  - TUI (BubbleTea): список с чекбоксами, фильтр /, детальный экран по Enter, batch-фикс
  - Batch-режимы: --json, --fix-all
  - Релизная автоматизация: .goreleaser.yml, scripts/install.sh
- **Файлы:** 20+ файлов, включая тесты (scanner, inspector)
- **Валидация:** `go vet ./...` — OK, `go test ./...` — 2/2 passed, `go build ./...` — OK
- **Риски:** TUI не протестирован на macOS < 14; amd64 сборка через goreleaser требует тестов

## 2026-07-03 (fix)
- **Что сделано:** Исправлен критический баг: `plutil -convert binary1` в `internal/inspector/plist.go:15` мутировал Info.plist при диагностике, ломая криптопечать подписи. 29 приложений было повреждено при тестовом запуске.
- **Файлы:** `internal/inspector/plist.go` (удалены строки 15-16)
- **Валидация:** `go vet ./...` OK, `go test ./...` 2/2, `go build ./...` OK
- **Исправление для пользователя:** `sudo spctl --master-disable` восстанавливает запуск повреждённых приложений; для постоянного решения — переустановить приложения из офиц. источников и `sudo spctl --master-enable`
