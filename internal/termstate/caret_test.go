package termstate

import (
	"io"
	"strings"
	"testing"
)

// An arrow crosses one displayed character: a lam-alef ligature is two typed
// letters, an emoji two cells but one letter.
func TestArrowsCrossWholeCharacters(t *testing.T) {
	for _, tc := range []struct {
		text     string
		back, dx int
		want     int
	}{
		{"بلا", 0, 1, -2},   // from the end, right over لا
		{"بلا", 2, -1, 2},   // and back
		{"كتاب", 0, 1, -1},  // plain letters
		{"a✅b", 1, -1, -1},  // over the emoji
		{"قال ✅", 0, 1, -1}, // the same in RTL text
	} {
		e := NewInline(io.Discard, 40, 2, 0)
		_, _ = e.Write([]byte(tc.text + strings.Repeat("\b", tc.back)))
		if n, _ := e.Caret().Step(tc.dx); n != tc.want {
			t.Errorf("%q back %d, dx %d: step %d, want %d (%v)", tc.text, tc.back, tc.dx, n, tc.want, *e.Caret())
		}
	}
}
