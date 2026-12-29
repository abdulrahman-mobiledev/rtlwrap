package termstate

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/Har2yQn78/rtlwrap/internal/shape"
	"github.com/Har2yQn78/rtlwrap/internal/vt10x"
)

// draw lays rows of cells out as Claude Code does, with a line between all rows.
func draw(widths []int, rows ...[]string) []string {
	rule := func(l, m, r string) string {
		var parts []string
		for _, w := range widths {
			parts = append(parts, strings.Repeat("─", w+2))
		}
		return "  " + l + strings.Join(parts, m) + r
	}
	lines := []string{rule("┌", "┬", "┐")}
	for i, row := range rows {
		if i > 0 {
			lines = append(lines, rule("├", "┼", "┤"))
		}
		s := "  "
		for k, w := range widths {
			s += "│ " + row[k] + strings.Repeat(" ", w-len([]rune(row[k]))) + " "
		}
		lines = append(lines, s+"│")
	}
	return append(lines, rule("└", "┴", "┘"))
}

// columns returns the logical text of the cells of a painted row, left to right.
func columns(line string) []string {
	var cells []string
	for _, cell := range strings.Split(strings.Trim(strings.TrimSpace(line), "│"), "│") {
		cells = append(cells, strings.TrimSpace(shape.Unshape(strings.TrimSpace(cell))))
	}
	return cells
}

func aligned(t *testing.T, lines []string) {
	t.Helper()
	want := fmt.Sprint(borders(lines[0]))
	for _, line := range lines {
		if got := fmt.Sprint(borders(line)); got != want {
			t.Errorf("borders at %s, want %s\n%s", got, want, line)
		}
	}
}

var solutions = draw([]int{14, 8, 20},
	[]string{"الحل", "ميزته", "عيبه"},
	[]string{"أ. نستنتجها", "API", "لا ينفع لإدارة"},
	[]string{"ب. نسجلها", "دقيقة", "Web code"})

func TestArabicTableRunsRightToLeft(t *testing.T) {
	lines, store := sentences(t, strings.Join(solutions, "\r\n"), 60, len(solutions))
	t.Log("\n" + strings.Join(lines, "\n"))
	aligned(t, lines)
	for i, want := range map[int]string{1: "عيبه,ميزته,الحل", 3: "لا ينفع لإدارة,API,أ. نستنتجها", 5: "Web code,دقيقة,ب. نسجلها"} {
		if got := strings.Join(columns(lines[i]), ","); got != want {
			t.Errorf("row %d shows %s, want %s", i, got, want)
		}
	}
	for y, r := range map[int]string{0: "┌┬┐", 2: "├┼┤", len(lines) - 1: "└┴┘"} {
		if got := strings.NewReplacer("─", "", " ", "").Replace(lines[y]); got != string([]rune(r)[0])+strings.Repeat(string([]rune(r)[1]), 2)+string([]rune(r)[2]) {
			t.Errorf("line drawn %q", lines[y])
		}
	}
	// Copying the table, or one of its rows, gives the source.
	if got, ok := store.Restore(strings.Join(lines, "\n")); !ok || got != strings.Join(solutions, "\n") {
		t.Errorf("copied\n%s", got)
	}
	for i := 1; i < len(lines); i += 2 {
		if got, _ := store.Restore(lines[i]); got != solutions[i] {
			t.Errorf("copied %q, want %q", got, solutions[i])
		}
	}
}

// Everything else is painted exactly where the program put it.
func TestOtherTablesStayLeftToRight(t *testing.T) {
	for name, lines := range map[string][]string{
		"english": draw([]int{8, 8}, []string{"Name", "Status"}, []string{"api", "ok"}, []string{"web", "failed"}),
		"box":     {"╭──────────╮", "│ hello    │", "╰──────────╯"},
		"titled":  {"╭─ Files ─┬─────╮", "│ a       │ b   │", "╰─────────┴─────╯"},
		"pipes":   {"| Name | Status |", "|------|--------|", "| api  | ok     |"},
		"tree":    {"├── src", "│   └── main.go", "└── docs"},
	} {
		got, _ := sentences(t, strings.Join(lines, "\r\n"), 60, len(lines))
		if strings.Join(got, "\n") != strings.Join(lines, "\n") {
			t.Errorf("%s painted\n%s", name, strings.Join(got, "\n"))
		}
	}
	first := func(want string, lines []string) {
		t.Helper()
		got, _ := sentences(t, strings.Join(lines, "\r\n"), 70, len(lines))
		if c := columns(got[1]); c[0] != want {
			t.Errorf("header painted %q", c)
		}
	}
	first("Field", draw([]int{10, 14}, []string{"Field", "Value"}, []string{"الاسم", "محمد علي"}))
	first("Saved", draw([]int{10, 12, 14}, []string{"Saved", "«اللون»", "«نوع الملف»"}, []string{"Saudi", "read-only", "hidden"}))
	merged := draw([]int{10, 10}, []string{"الاسم", "الحالة"}, []string{"أول", "تاني"})
	merged[2] = strings.Replace(merged[2], "┼", "┴", 1)
	merged[3] = "  │ خانة واحدة على العمودين │"
	first("الاسم", merged)
	// The first word deciding means programs' own order, as before.
	plain, _ := paint(t, strings.Join(solutions, "\r\n"), 60, len(solutions))
	if c := columns(plain[1]); c[0] != "الحل" {
		t.Errorf("mirrored under --auto-direction: %q", c)
	}
}

func TestMixedHeadersFollowTheBody(t *testing.T) {
	for _, tc := range []struct {
		header, row []string
		rtl         bool
	}{
		{[]string{"السيرفر", "S24", "A15"}, []string{"تحميل الصفحة", "٦٢ ثانية", "62"}, true},
		{[]string{"رقم الطلب", "Type", "Stage"}, []string{"1001", "none", "front door"}, false},
		{[]string{"", "", ""}, []string{"الاسم", "محمد", "ok"}, true},
		{[]string{"", "", ""}, []string{"Username", "user1", "ok"}, false},
		{[]string{"#", "الاسم", "API"}, []string{"1", "سيرفر", "شغال"}, true},
	} {
		lines, _ := sentences(t, strings.Join(draw([]int{14, 14, 14}, tc.header, tc.row), "\r\n"), 70, 5)
		if got := columns(lines[3])[2] == tc.row[0]; got != tc.rtl {
			t.Errorf("%q %q mirrored = %v", tc.header, tc.row, got)
		}
	}
}

// A table is painted the same at every moment: while its rows arrive, when its
// top has scrolled away, and for the rows that enter the scrollback.
func TestTableKeepsItsDirectionWhileScrolling(t *testing.T) {
	const cols, rows = 60, 6
	english := draw([]int{14, 8, 20}, []string{"Name", "Status", "Notes"}, []string{"api", "ok", "none"}, []string{"web", "failed", "الاسم لازم يتغير"})
	text := append(append(append([]string{"كلام قبل الجدول"}, solutions...), "", "كلام بعد الجدول", ""), english...)
	want, _ := sentences(t, strings.Join(text, "\r\n"), cols, len(text))
	for _, chunk := range []int{1, 3, len(text)} {
		var out bytes.Buffer
		e := NewInline(&out, cols, rows, 0)
		e.SetDirection(shape.Sentence)
		host := vt10x.New(vt10x.WithSize(cols, rows))
		var history []string
		host.SetScrollCallback(func(lines [][]vt10x.Glyph) {
			for _, cells := range lines {
				s := ""
				for _, g := range cells {
					if g.Char == 0 {
						g.Char = ' '
					}
					s += string(g.Char)
				}
				history = append(history, strings.TrimRight(s, " "))
			}
		})
		for i := 0; i < len(text); i += chunk {
			part := strings.Join(text[i:min(i+chunk, len(text))], "\r\n")
			if i > 0 {
				part = "\r\n" + part
			}
			if _, err := e.Write([]byte(part)); err != nil {
				t.Fatal(err)
			}
			_, _ = host.Write(out.Bytes())
			out.Reset()
		}
		for y := 0; y < rows; y++ {
			s := ""
			for x := 0; x < cols; x++ {
				if c := host.Cell(x, y).Char; c != 0 {
					s += string(c)
				} else {
					s += " "
				}
			}
			history = append(history, strings.TrimRight(s, " "))
		}
		if got := strings.Join(history, "\n"); got != strings.Join(want, "\n") {
			t.Errorf("in chunks of %d rows:\n%s\nwant\n%s", chunk, got, strings.Join(want, "\n"))
		}
	}
}

// A full-screen program scrolls by itself, so the header can be out of sight.
func TestTableWithoutItsHeader(t *testing.T) {
	var out bytes.Buffer
	e := New(&out, 60, len(solutions))
	e.SetDirection(shape.Sentence)
	_, _ = e.Write([]byte(strings.Join(solutions, "\r\n")))
	_, _ = e.Write([]byte("\x1b[2J\x1b[H" + strings.Join(solutions[4:], "\r\n")))
	lines := screen(out.Bytes(), 60, len(solutions))
	if got := columns(lines[1]); got[2] != "ب. نسجلها" {
		t.Errorf("painted %q", got)
	}
}
