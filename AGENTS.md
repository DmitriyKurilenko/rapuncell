# AGENTS: Protocol for This Repository

## Project Overview

### Структура репозитория

## Mandatory Read Order Before Any Code Change
1. `docs/TASK_STATE.md`
2. `docs/DECISIONS.md`
3. `docs/KNOWN_ISSUES.md`
4. `docs/DEV_LOG.md` (latest entries first)
5. Current task file (`TASKS/*.md` when present)

If instructions conflict — STOP and ask user.

## Update Ritual (After Non-Trivial Changes)
1. `docs/DECISIONS.md` — если изменилось поведение/инвариант
2. `docs/TASK_STATE.md` — обновить статус (done/in-progress/blocked)
3. `docs/DEV_LOG.md` — дата, файлы, валидация, риски
4. `docs/KNOWN_ISSUES.md` — если найден или закрыт баг
5. `docs/RELEASE_NOTES.md` — если изменение видно пользователю:
   - Язык: русский
   - Группировка по дате → «Новое», «Улучшения», «Исправления»

## Validation Baseline
1. `go vet ./...`
2. `go test ./... -count=1 -timeout 30s`
3. `go build ./...`
4. Manual TUI smoke test (`go run ./cmd/rapuncell`)

If any step fails — fix and rerun. Partial validation ≠ done.

## Decision Rules (Self-Limitation)
1. Если выполнение одной задачи занимает больше 2 итераций — остановись и спроси.
2. Если что-то непонятно из известных знаний — спроси.
3. Если не уверен на 100% что делать — спроси.
4. Если есть разные варианты решения — спроси.
5. Никогда не зацикливайся на одной проблеме. Если не нашлось решения за 2 итерации — спроси.
