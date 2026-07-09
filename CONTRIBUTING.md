# Contributing

## Требования

- Go 1.23+
- macOS 13+ (Ventura и новее)
- `golangci-lint` (опционально, для локального линтинга)

## Запуск

```bash
go run ./cmd/rapuncell
```

## Тесты

```bash
make validate
```

`make validate` запускает `go vet ./...`, `go test ./... -count=1 -timeout 30s` и `go build ./...`.

## Структура

```
cmd/rapuncell/        — точка входа
internal/
  scanner/            — сбор .app из /Applications, ~/Applications
  inspector/          — диагностика (quarantine, gatekeeper, codesign, ...)
  fixer/              — исправления
  model/              — общие структуры данных
  tui/                — BubbleTea интерфейс
```

## Как контрибьютить

1. Форк, ветка от `main`
2. Код + тесты
3. `make validate` перед PR
4. PR с описанием изменений

## Safety requirements

- Inspector должен оставаться read-only.
- Новые мутирующие операции должны идти через `internal/fixer`.
- Рискованные repair-действия требуют явного opt-in пользователя.
- Не добавляйте скрипты, которые массово переподписывают приложения, отключают Gatekeeper глобально или меняют права вне `.app`.
