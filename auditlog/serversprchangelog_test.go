package auditlog

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestClipRunes: обрезка значений истории карточки до размеров колонок
// (PostgreSQL varchar(N) не обрезает сам, а возвращает ошибку
// "value too long for type character varying(N)" - см. 2026-12-04).
func TestClipRunes(t *testing.T) {
	long := strings.Repeat("Я", 700)

	cases := []struct {
		name string
		in   string
		n    int
		want int // максимальная длина результата в рунах
	}{
		{"короче лимита", "короткая строка", 512, 15},
		{"ровно лимит", strings.Repeat("a", 512), 512, 512},
		{"длиннее лимита", long, 512, 512},
		{"лимит 1", long, 1, 1},
		{"лимит 0", long, 0, 0},
	}
	for _, c := range cases {
		got := clipRunes(c.in, c.n)
		if utf8.RuneCountInString(got) > c.want {
			t.Errorf("%s: длина %d рун, максимум %d", c.name, utf8.RuneCountInString(got), c.want)
		}
		if c.n > 0 && utf8.RuneCountInString(c.in) > c.n && !strings.HasSuffix(got, "…") {
			t.Errorf("%s: обрезанное значение должно заканчиваться многоточием: %q", c.name, got)
		}
		if utf8.RuneCountInString(c.in) <= c.n && got != c.in {
			t.Errorf("%s: короткое значение не должно меняться", c.name)
		}
	}
}

// TestClipRunesUTF8: многобайтовые символы не должны разрываться.
func TestClipRunesUTF8(t *testing.T) {
	got := clipRunes(strings.Repeat("Ж", 10), 5)
	if !utf8.ValidString(got) {
		t.Fatalf("получена невалидная UTF-8 строка: %q", got)
	}
	if utf8.RuneCountInString(got) != 5 {
		t.Fatalf("длина %d рун, ожидалось 5", utf8.RuneCountInString(got))
	}
}
