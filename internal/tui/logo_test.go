package tui

import (
	"strings"
	"testing"
)

// visibleWidth считает визуальную ширину строки с учётом ANSI-codes
// (нам они не нужны для ASCII-логотипа, но утилита полезна и для
// других тестов в пакете).
func visibleWidth(s string) int {
	w := 0
	for i := 0; i < len(s); {
		b := s[i]
		if b == 0x1b {
			if i+1 < len(s) && s[i+1] == '[' {
				j := i + 2
				for j < len(s) {
					c := s[j]
					j++
					if c >= 0x40 && c <= 0x7e {
						break
					}
				}
				i = j
				continue
			}
			j := i + 1
			for j < len(s) {
				c := s[j]
				j++
				if c >= 0x40 && c <= 0x7e {
					break
				}
			}
			i = j
			continue
		}
		// Decode one rune and advance by its UTF-8 width.
		_, size := decodeRuneAt(s, i)
		i += size
		w++
	}
	return w
}

func decodeRuneAt(s string, i int) (rune, int) {
	if i >= len(s) {
		return 0, 0
	}
	c := s[i]
	switch {
	case c < 0x80:
		return rune(c), 1
	case c < 0xc0:
		return 0xfffd, 1
	case c < 0xe0:
		if i+1 >= len(s) {
			return 0xfffd, 1
		}
		return rune(c&0x1f)<<6 | rune(s[i+1]&0x3f), 2
	case c < 0xf0:
		if i+2 >= len(s) {
			return 0xfffd, 1
		}
		return rune(c&0x0f)<<12 | rune(s[i+1]&0x3f)<<6 | rune(s[i+2]&0x3f), 3
	default:
		if i+3 >= len(s) {
			return 0xfffd, 1
		}
		return rune(c&0x07)<<18 | rune(s[i+1]&0x3f)<<12 | rune(s[i+2]&0x3f)<<6 | rune(s[i+3]&0x3f), 4
	}
}

func TestHasEmbeddedLogo(t *testing.T) {
	if !HasEmbeddedLogo() {
		t.Fatal("expected logo.txt to be embedded")
	}
	if len(strings.TrimSpace(logoTxt)) < 100 {
		t.Fatalf("embedded logo suspiciously small: %d bytes", len(logoTxt))
	}
}

func TestRenderLogo_AsIsWhenFits(t *testing.T) {
	out := RenderLogo(0)
	// Логотип ASCII-арт начинается с символа полного блока █ и должен
	// содержать все строки исходного файла.
	rawLines := strings.Split(strings.TrimRight(logoTxt, "\n"), "\n")
	outLines := strings.Split(out, "\n")
	if len(outLines) != len(rawLines) {
		t.Fatalf("expected %d lines, got %d", len(rawLines), len(outLines))
	}
	for i, l := range rawLines {
		if outLines[i] != l {
			t.Fatalf("line %d mismatch:\nwant %q\ngot  %q", i, l, outLines[i])
		}
	}
}

func TestRenderLogo_TruncatesToWidth(t *testing.T) {
	const maxW = 40
	out := RenderLogo(maxW)
	for i, l := range strings.Split(out, "\n") {
		if w := visibleWidth(l); w > maxW {
			t.Fatalf("line %d width %d > %d: %q", i, w, maxW, l)
		}
	}
}

func TestRenderLogo_VeryNarrowTerm(t *testing.T) {
	// На очень узком терминале не должно падать, должна быть хоть
	// какая-то выдача с многоточием.
	out := RenderLogo(8)
	if out == "" {
		t.Fatal("expected non-empty output for narrow term")
	}
	for _, l := range strings.Split(out, "\n") {
		if w := visibleWidth(l); w > 8 {
			t.Fatalf("line exceeds budget: %d > 8: %q", w, l)
		}
	}
}

func TestRenderLogo_HasExpectedGlyphs(t *testing.T) {
	out := RenderLogo(0)
	// Логотип использует символы блочной штриховки. ASCII-логотип
	// обязательно содержит "█" и "░".
	if !strings.Contains(out, "█") {
		t.Fatal("expected logo to contain full block character (█)")
	}
	if !strings.Contains(out, "░") {
		t.Fatal("expected logo to contain light shade character (░)")
	}
}

func TestCenterLogo_PadsToWidth(t *testing.T) {
	// Берём с запасом, чтобы логотип гарантированно вмещался и
	// можно было проверить точное значение gap.
	const w = 200
	out := CenterLogo(w)
	if w <= logoRawWidth {
		t.Skipf("terminal %d too narrow for logo width %d", w, logoRawWidth)
	}

	// CenterLogo префиксует каждую строку gap пробелами. Проверяем
	// это по сырым строкам логотипа, а не по визуальной ширине
	// (т.к. первая строка логотипа сама начинается с пробела, и
	// счёт «всех ведущих пробелов» ввёл бы в заблуждение).
	wantGap := (w - logoRawWidth) / 2
	rawLines := strings.Split(strings.TrimRight(logoTxt, "\n"), "\n")
	lines := strings.Split(out, "\n")
	if len(lines) != len(rawLines) {
		t.Fatalf("line count mismatch: %d vs %d", len(lines), len(rawLines))
	}
	for i, l := range lines {
		// Должно начинаться ровно с wantGap пробелов, потом —
		// исходная строка логотипа.
		want := strings.Repeat(" ", wantGap) + rawLines[i]
		if l != want {
			t.Fatalf("line %d mismatch:\nwant %q\ngot  %q", i, want, l)
		}
	}
}

func TestCenterLogo_LogoWiderThanTerminal(t *testing.T) {
	// Если терминал уже логотипа — CenterLogo возвращает as-is без
	// отрицательных паддингов.
	logoW := logoRawWidth
	if logoW == 0 {
		t.Skip("logo has zero width")
	}
	out := CenterLogo(logoW - 1)
	rawLines := strings.Split(strings.TrimRight(logoTxt, "\n"), "\n")
	lines := strings.Split(out, "\n")
	if len(lines) != len(rawLines) {
		t.Fatalf("line count mismatch: %d vs %d", len(lines), len(rawLines))
	}
	for i, l := range lines {
		if l != rawLines[i] {
			t.Fatalf("line %d should be unchanged when terminal too narrow; got %q", i, l)
		}
	}
}
