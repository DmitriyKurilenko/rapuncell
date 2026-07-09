# Известные проблемы

## Исправлено: release workflow и install.sh расходились по формату артефактов (2026-07-09)
- **Симптом:** `scripts/install.sh` ожидал архивы вида `rapuncell_<version>_darwin_<arch>.tar.gz`, но GitHub Release workflow выкладывал сырой бинарник `rapuncell-darwin-arm64`. Установка из релиза не могла работать.
- **Дополнительно:** install script использовал `${OS,,}`, что не поддерживается штатным macOS Bash 3.2.
- **Исправление:** Release workflow теперь собирает tar.gz для `arm64` и `amd64`, добавляет `checksums.txt`, а install script строит имя архива через POSIX-совместимый `tr` и убирает `v` только из имени файла.

## Отменено и переделано: логотип (2026-07-04)
- **Первая попытка (отменена):** half-block ANSI-рендер из PNG `logo.png` дал нечитабельный результат — тёмный фон PNG и недостаточный контраст блочных символов.
- **Вторая попытка (текущая, OK):** ASCII-арт из `logo.txt` через `//go:embed`. Шрифт — figlet-стиль с символами `█` (полный блок) и `░` (светлая штриховка). Читается на любом терминале, не требует truecolor, ширина 90 chars (помещается на 96+ cols, обрезается с `...` на более узких).
- **Файлы:** `internal/tui/logo.go` (рендерер), `internal/tui/logo.txt` (источник), `internal/tui/logo_test.go` (тесты), `internal/safety/safety_test.go` (тест на наличие файла), `internal/tui/view.go` (splash + help).
- **Тесты:** `TestHasEmbeddedLogo`, `TestRenderLogo_AsIsWhenFits`, `TestRenderLogo_TruncatesToWidth`, `TestRenderLogo_VeryNarrowTerm`, `TestRenderLogo_HasExpectedGlyphs`, `TestCenterLogo_PadsToWidth`, `TestCenterLogo_LogoWiderThanTerminal`, `TestTuiPackageEmbedsLogoTxtFromInternalTui`, `TestLogoEmbedUsedInCode`.

## Исправлено: статус в таблице не обновлялся после фикса (2026-07-04)
- **Симптом:** После safe fix (или advanced repair) и возврата на главный экран приложение всё ещё показывало старый статус (например, `DMG damaged_bundle`), даже если quarantine был фактически снят.
- **Корневая причина:** В `appInspectedMsg`-обработчике условие завершения реинспекции было `m.inspected >= len(m.apps)`, а должно быть `m.inspected >= m.inspectionTotal`. Для одного изменённого app из 50 счётчик доходил до 1 и зависал — `m.inspecting` оставался `true`, экран не перерисовывался.
- **Исправление:** В `Model` добавлено поле `inspectionTotal`. `returnToMain` выставляет его равным количеству запланированных команд, `appInspectedMsg` сравнивает `m.inspected >= m.inspectionTotal`. Плюс `len(cmds) == 0` в `returnToMain` сразу возвращает на main без реинспекции, если ничего не менялось.
- **Тест:** `TestReinspectionFlowEndToEnd` и `TestUserScenarioFullFlow` в `internal/tui/model_test.go`.

## Исправлено: на экране progress не было индикатора работы (2026-07-04)
- **Симптом:** При сканировании или фиксе пользователь видел только статичную надпись «Scanning 50 apps...» без движения. Непонятно, идёт ли процесс.
- **Исправление:** Добавлен 10-кадровый braille-spinner (8 раз/сек) + явный счётчик `X/N (P%)` + метка фазы (`scan`/`fix`/`reinspect`). Реализовано через `tea.Tick(125ms)` и `spinnerTickMsg`. Самоподдерживается только пока `m.inspecting == true`, чтобы не грузить CPU в idle.
- **Тест:** `TestSpinnerAdvancesOnlyWhileInspecting`, `TestProgressScreenRendersSpinner`.

## Исправлено: xattr: [Errno 1] Operation not permitted ломал любой фикс (2026-07-04)
- **Симптом:** `xattr -cr` падал с `EPERM` на любом `.app`, где хотя бы один вложенный файл был защищён SIP или принадлежал другому пользователю. Это касалось почти любого системного или частично заблокированного бандла.
- **Риск:** Пользователь видел `FAIL` в TUI и думал, что фикс не работает, хотя сама quarantine на root-уровне могла успешно сниматься.
- **Исправление:** `RemoveQuarantine` переписан на `xattr -d com.apple.quarantine` per-file с per-file tolerance: ошибки на отдельных файлах попадают в `SkippedPaths`, обход продолжается, `result.Fixed` показывает `N path(s) cleaned, M skipped`. `Skipped` (а не `Unfixed`) — корректная семантика для permission-ошибки.
- **Дополнительно:** Source-level test `TestFixerDoesNotClearAllXattrs` запрещает возврат к `xattr -cr` (стирает все xattrs, включая `com.apple.provenance` и Spotlight metadata).

## Известно: safe fix не открывает приложение автоматически
- **Симптом:** Пользователь сообщил, что после запуска инструмента на Telegram он «как не открывался, так и не открывается».
- **Контекст:** На современной macOS (Sonoma/Sequoia) одного снятия `com.apple.quarantine` часто **недостаточно** для запуска unsigned приложения или приложения с revoked developer signature. Gatekeeper требует нотаризации, ad-hoc подписи или явного разрешения через `spctl --add` / Sys Settings → Privacy & Security.
- **Что делает rapuncell по умолчанию:** `f` (safe fix) снимает quarantine и копию из App Translocation. Этого достаточно, если приложение просто было скачано из браузера и блокировалось карантином.
- **Что нужно для проблемных приложений (Telegram и т.п.):** Нажать `x` (Advanced Repair) и подтвердить — он выполнит ad-hoc sign + (опционально) `spctl --add`. Если и это не помогает — приложение нужно переустановить из официального источника (Telegram Desktop с `desktop.telegram.org`).
- **Roadmap:** будущая версия может добавить флаг `--open-after-fix`, который после успешного фикса вызывает `open <app>` (только для ad-hoc подписанных бандлов — не открываем то, чему пользователь явно не доверяет).

## Исправлено: после фикса TUI навязывал полный рескан (2026-07-04)
- **Симптом:** Нажатие `Enter` или `Esc` на экране результатов приводило к повторному сканированию `/Applications` (~несколько секунд) перед возвратом на главный экран. Это раздражало и делало фикс ощутимо медленным.
- **Исправление:** `updateResults` разделяет поведение: `Enter`/`Esc` → возврат на main (через `returnToMain`, который переинспектирует только изменённые apps); `R` → полный rescan; `Q` → quit.

## Исправлено: колонка BUNDLE в таблице делала layout кривым (2026-07-04)
- **Симптом:** В широких терминалах (≥ 112 cols) появлялась колонка BUNDLE с Bundle ID, что раздувало таблицу и сдвигало APP/VERSION/ISSUES.
- **Исправление:** Колонка BUNDLE удалена. Таблица рендерится через column-based `lipgloss.NewStyle().Width(w)` с фиксированной шириной колонок, а не через байтовый `%-*s`. Bundle ID остался в detail-экране.

## Исправлено: в репозитории оставался опасный recovery script (2026-07-04)
- **Симптом:** `scripts/fix-broken-apps.sh` содержал массовое копирование приложений, удаление metadata-файлов, ad-hoc переподпись, сборку pkg и установку через administrator privileges.
- **Риск:** Скрипт мог повторно повредить приложения или заменить доверенные подписи вне safe policy основной утилиты.
- **Исправление:** Скрипт удалён из shipped файлов. Добавлен source-level safety test, который запрещает вернуть этот файл.

## Исправлено: fixer мог заменять подписи ad-hoc без отдельного opt-in (2026-07-03)
- **Симптом:** Batch/TUI fix мог запускать `codesign --force --deep --sign -` для приложений с rejected Gatekeeper или unsigned status, заменяя исходную подпись разработчика ad-hoc подписью.
- **Риск:** Доверенная/notarized подпись могла быть потеряна, а приложение после этого выглядело изменённым для Gatekeeper.
- **Исправление:** `FixApp` / `FixApps` теперь безопасны по умолчанию: ad-hoc signing и замена подписи выключены и попадают в `FixResult.skipped`.
- **Advanced repair:** Возможности не удалены: unsigned apps можно подписать через `--allow-adhoc-sign`, существующую подпись заменить через `--replace-signature`, permissions repair включить через `--allow-permissions`, Gatekeeper allow-list через `--gatekeeper-allow`.
- **TUI:** Опасные действия доступны через отдельную клавишу `x` и отдельный экран подтверждения Advanced Repair.

## Исправлено: plutil -convert binary1 мутирует Info.plist (2026-07-03)
- **Симптом:** После сканирования приложения перестают запускаться с ошибкой Gatekeeper "invalid Info.plist (plist or signature have been modified)"
- **Причина:** `internal/inspector/plist.go` вызывал `plutil -convert binary1` — эта команда перезаписывает Info.plist на месте, что ломает sealed resources хеш кодовой подписи
- **Исправление:** Удалена мутирующая команда. `plutil -p` читает plist любого формата без модификации
- **Восстановление повреждённых приложений:** `sudo spctl --master-disable` (временно) или переустановка из официальных источников
