package termstate

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Har2yQn78/rtlwrap/internal/copytext"
	"github.com/Har2yQn78/rtlwrap/internal/vt10x"
)

// paint renders input and returns what the host terminal then shows, plus the
// store that watched it.
func paint(t *testing.T, input string, cols, rows int) ([]string, *copytext.Store) {
	t.Helper()
	t.Setenv("TERM_PROGRAM", "WarpTerminal")
	var out bytes.Buffer
	store := copytext.New(512)
	e := New(&out, cols, rows)
	e.SetRowObserver(store.Add)
	if _, err := e.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	return screen(out.Bytes(), cols, rows), store
}

func screen(out []byte, cols, rows int) []string {
	host := vt10x.New(vt10x.WithSize(cols, rows))
	_, _ = host.Write(out)
	lines := make([]string, rows)
	for y := range lines {
		var sb strings.Builder
		for x := 0; x < cols; x++ {
			g := host.Cell(x, y)
			if g.Char == vt10x.WideTail {
				continue
			}
			if g.Char == 0 {
				g.Char = ' '
			}
			sb.WriteRune(g.Char)
			sb.WriteString(g.Comb)
		}
		lines[y] = strings.TrimRight(sb.String(), " ")
	}
	return lines
}

// borders returns the columns holding vertical table lines.
func borders(line string) (cols []int) {
	host := vt10x.New(vt10x.WithSize(200, 1))
	_, _ = host.Write([]byte(line))
	for x := 0; x < 200; x++ {
		if strings.ContainsRune("│┌┬┐├┼┤└┴┘", host.Cell(x, 0).Char) {
			cols = append(cols, x)
		}
	}
	return cols
}

const table = "  ┌────────────────┬───────────┬────────────────────┬───────┐\r\n" +
	"  │ الاسم          │ الحالة    │ Notes              │ العدد │\r\n" +
	"  ├────────────────┼───────────┼────────────────────┼───────┤\r\n" +
	"  │ server         │ شغال      │ ok                 │ 12    │\r\n" +
	"  │ سلام           │ لا يعمل   │ failed             │ 7     │\r\n" +
	"  │ قاعدة البيانات │ ✅\r\x1b[24G تمام   │ الاتصال (SSL) شغال │ 100%  │\r\n" +
	"  │ جداً            │ ⚠️\r\x1b[24G تحذير  │ لا إله إلا الله    │ ١٢٣   │\r\n" +
	"  └────────────────┴───────────┴────────────────────┴───────┘"

func TestArabicTableKeepsItsColumns(t *testing.T) {
	lines, _ := paint(t, table, 80, 8)
	t.Log("\n" + strings.Join(lines, "\n"))
	want := borders(lines[0])
	if len(want) != 5 {
		t.Fatalf("test table has borders at %v", want)
	}
	for y, line := range lines {
		got := borders(line)
		if len(got) != len(want) {
			t.Fatalf("row %d borders at %v, want %v\n%s", y, got, want, line)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("row %d borders at %v, want %v\n%s", y, got, want, line)
				break
			}
		}
	}
	// Column order is the program's: the first column stays first.
	if i, j := strings.Index(lines[1], "ﻢﺳﻻﺍ"), strings.Index(lines[1], "Notes"); i < 0 || j < i {
		t.Errorf("columns reordered: %s", lines[1])
	}
}

func TestCopiedArabicTableIsTheSource(t *testing.T) {
	lines, store := paint(t, table, 80, 8)
	got, ok := store.Restore(strings.Join(lines, "\n"))
	want := strings.NewReplacer("\r\x1b[24G", "", "\r\n", "\n").Replace(table)
	if !ok || got != want {
		t.Fatalf("restored %v\n%s\nwant\n%s", ok, got, want)
	}
}

func TestCopiedArabicText(t *testing.T) {
	const text = "هذا سؤال لا يحتاج إلى إجابة\r\nالملف config.json (رقم 12) جاهز جداً\r\nplain english\r\nrun npm install الأول لازم"
	lines, store := paint(t, text, 60, 5)
	t.Log("\n" + strings.Join(lines, "\n"))
	all := strings.TrimRight(strings.Join(lines, "\n"), "\n")
	if got, ok := store.Restore(all); !ok || got != strings.ReplaceAll(text, "\r", "") {
		t.Errorf("whole = %v %q", ok, got)
	}
	word := func(line, visual, want string) {
		t.Helper()
		if !strings.Contains(line, visual) {
			t.Fatalf("%q not shown in %q", visual, line)
		}
		if got, _, _ := store.RestoreShaped(visual); got != want {
			t.Errorf("selecting %q = %q, want %q", visual, got, want)
		}
	}
	word(lines[0], "ﺝﺎﺘﺤﻳ ﻻ", "لا يحتاج")
	word(lines[0], "ﻻ", "لا")
	// A selection crossing a direction change is still in reading order.
	word(lines[3], "install ﻡﺯﻻ", "install لازم")
}

// Rows older than the store, or drawn by another tab, are recomputed.
func TestCopiedArabicFromUnknownRows(t *testing.T) {
	lines, _ := paint(t, "هذا سؤال لا يحتاج إلى إجابة\r\nالملف config.json (رقم 12) جاهز\r\nrun الأمر now\r\n"+
		"│ الاسم    │ لا يعمل │ ok (12) │\r\nجداً", 60, 5)
	want := []string{"هذا سؤال لا يحتاج إلى إجابة", "الملف config.json (رقم 12) جاهز", "run الأمر now",
		"│ الاسم │ لا يعمل │ ok (12) │", "جداً"}
	empty := copytext.New(8)
	for i, line := range lines {
		got, matched, changed := empty.RestoreShaped(line)
		if i == 3 {
			got = strings.Join(strings.Fields(got), " ")
		}
		if matched || !changed || got != want[i] {
			t.Errorf("RestoreShaped(%q) = %q %v %v, want %q", line, got, matched, changed, want[i])
		}
	}
	for _, s := range []string{"plain", "نص عادي", "שלום"} {
		if got, _, changed := empty.RestoreShaped(s); changed || got != s {
			t.Errorf("ordinary text %q became %q", s, got)
		}
	}
}

func TestCursorAfterLamAlef(t *testing.T) {
	var out bytes.Buffer
	e := NewInline(&out, 20, 2, 0)
	_, _ = e.Write([]byte("لا"))
	if !strings.HasSuffix(out.String(), "\x1b[1;19H\x1b[?25h") { // one cell painted, at column 20
		t.Errorf("cursor after ligature: %q", out.String())
	}
}

func TestTreeBranchesStayInPlace(t *testing.T) {
	lines, store := paint(t, "├── src\r\n│   ├── ملف لا\r\n└── مجلد", 40, 3)
	if !strings.HasPrefix(lines[1], "│   ├── ") || !strings.HasPrefix(lines[2], "└── ") {
		t.Errorf("branches moved:\n%s", strings.Join(lines, "\n"))
	}
	if got, _ := store.Restore(strings.Join(lines, "\n")); got != "├── src\n│   ├── ملف لا\n└── مجلد" {
		t.Errorf("copied %q", got)
	}
}
