# TODO — живой трекер задач

> Обновлено: 2026-07-10

---

## 📍 Где сейчас

Все фазы 0-7 завершены. Проект опубликован на GitHub, релиз v0.2.0 создан.
Дальше: проверить install script на чистой машине и решить Homebrew tap.

---

## 🔜 Дальше (приоритет, можно делать сейчас)

- [x] Подтвердить фактический GitHub owner из VS Code/GitHub setup (`DmitriyKurilenko`)
- [x] Создать GitHub-репозиторий и запушить код
- [x] Создать tag `v0.2.0` и GitHub Release
- [ ] Создать Homebrew tap repository для formula
- [ ] Протестировать TUI вручную на реальных .app

---

## 📋 Бэклог

- [ ] `codesign --display --entitlements -` — детальный просмотр entitlements в TUI
- [ ] Чтение TCC.db — просмотр разрешений (камера, микрофон, файлы)
- [ ] Режим read-only отчёта — `rapuncell --report` (человекочитаемый)
- [ ] Подсветка строк в TUI цветом статуса
- [ ] Горячие клавиши: `gg`/`G` — в начало/конец списка

---

## 🚫 Внешние блокеры

- [ ] GitHub repo — без репозитория нельзя настроить goreleaser и CI

---

## ✅ Свежесделанное

- Режим `--json`: полная диагностика в JSON
- Режим `--fix-all`: batch-фикс без TUI
- `.goreleaser.yml` + `scripts/install.sh`
- Детальный экран TUI: Enter открывает полную диагностику приложения
- GitHub publishing pack: release archives, installer compatibility, issue templates, PR template, security policy, Dependabot, publishing checklist
