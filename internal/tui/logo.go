package tui

import (
	_ "embed"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// logoTxt — ASCII-логотип rapuncell, встроенный на этапе компиляции.
// Источник правды: internal/tui/logo.txt. При ребрендинге достаточно
// заменить файл и пересобрать бинарь.
//
//go:embed logo.txt
var logoTxt string

// logoRawLines — кэш разбитого на строки логотипа. Используется и для
// быстрого центрирования, и для усечения в узких терминалах.
var logoRawLines = func() []string {
	lines := strings.Split(logoTxt, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}()

// logoRawWidth — естественная ширина логотипа (все строки ASCII, так
// что byte-width == visual-width == rune-width).
var logoRawWidth = func() int {
	w := 0
	for _, l := range logoRawLines {
		if lw := lipgloss.Width(l); lw > w {
			w = lw
		}
	}
	return w
}()

// RenderLogo возвращает ASCII-логотип rapuncell, обрезанный по
// `maxWidth` (если терминал уже логотипа). При maxWidth <= 0
// возвращается как есть.
//
// Логика обрезки:
//   - если все строки помещаются — выводим без изменений;
//   - иначе — обрезаем каждую строку до maxWidth-3 и заменяем хвост
//     на "..." (это безопаснее, чем симметричный crop, потому что
//     ASCII-арт читается слева направо, левая часть важнее).
func RenderLogo(maxWidth int) string {
	if maxWidth <= 0 {
		return strings.Join(logoRawLines, "\n")
	}
	if logoRawWidth <= maxWidth {
		return strings.Join(logoRawLines, "\n")
	}

	out := make([]string, 0, len(logoRawLines))
	budget := maxWidth
	if budget < 8 {
		budget = 8
	}
	tail := 3
	if budget <= tail {
		tail = budget - 1
	}
	head := budget - tail
	for _, l := range logoRawLines {
		w := lipgloss.Width(l)
		if w <= budget {
			out = append(out, l)
			continue
		}
		// Берём первые `head` байт; ASCII-арт байт-безопасен, и
		// lipgloss.Width считает так же, как len, потому что логотип
		// состоит только из ASCII-символов.
		out = append(out, l[:head]+strings.Repeat(".", tail))
	}
	return strings.Join(out, "\n")
}

// CenterLogo центрирует логотип относительно `width`. Если логотип
// шире терминала — не обрезает (это делает RenderLogo), а просто
// выравнивает влево.
func CenterLogo(width int) string {
	if width <= 0 || logoRawWidth >= width {
		return strings.Join(logoRawLines, "\n")
	}
	pad := (width - logoRawWidth) / 2
	if pad <= 0 {
		return strings.Join(logoRawLines, "\n")
	}
	gap := strings.Repeat(" ", pad)
	lines := make([]string, len(logoRawLines))
	for i, l := range logoRawLines {
		lines[i] = gap + l
	}
	return strings.Join(lines, "\n")
}

// HasEmbeddedLogo — true, если logo.txt был встроен.
func HasEmbeddedLogo() bool {
	return strings.TrimSpace(logoTxt) != ""
}
