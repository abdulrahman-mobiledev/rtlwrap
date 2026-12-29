package termstate

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Har2yQn78/rtlwrap/internal/copytext"
	"github.com/Har2yQn78/rtlwrap/internal/shape"
)

// wrapped breaks an item as Claude Code does: at spaces, with a hanging indent.
func wrapped(text string, cols int, hang string) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case len([]rune(line))+1+len([]rune(word)) > cols-1:
			lines = append(lines, line)
			line = hang + word
		default:
			line += " " + word
		}
	}
	return append(lines, line)
}

func sentences(t *testing.T, input string, cols, rows int) ([]string, *copytext.Store) {
	t.Helper()
	var out bytes.Buffer
	store := copytext.New(512)
	e := New(&out, cols, rows)
	e.SetDirection(shape.Sentence)
	e.SetRowObserver(store.Add)
	if _, err := e.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	return screen(out.Bytes(), cols, rows), store
}

// right reports whether line is painted against the right edge.
func right(line string, cols int) bool {
	return len([]rune(line)) >= cols-6 && strings.HasPrefix(line, " ")
}

const controller = "3. الـ controller بيبني الـ dependencies بنفسه بـ static state بدل DI (Options + ValidateOnStart)."

func TestArabicItemsOpeningInEnglish(t *testing.T) {
	const cols = 100
	items := []string{
		"5. CBOR parser مكتوب بالإيد (DataMap.cs) بدل الرسمي.",
		"6. Default صامت في IsInStock (PriceParser.cs:197-218).",
		"- Apple مش محددة الـ encoding، والكود بيخمن شكلين.",
		"- OrderNumbers.cs:21: static Shared.",
	}
	lines, store := sentences(t, strings.Join(items, "\r\n")+"\r\n", cols, 6)
	t.Log("\n" + strings.Join(lines, "\n"))
	for i, line := range lines[:3] {
		if !right(line, cols) {
			t.Errorf("not right-to-left: %q", line)
		}
		if got, ok := store.Restore(strings.TrimSpace(line)); !ok || got != items[i] {
			t.Errorf("copied %q, want %q", got, items[i])
		}
	}
	if lines[3] != items[3] {
		t.Errorf("English item changed: %q", lines[3])
	}
}

// Every row of a wrapped item takes the item's direction, including one that is
// all English, and can still be copied.
func TestWrappedItemKeepsOneDirection(t *testing.T) {
	const cols = 82
	rows := wrapped(controller, cols, "   ")
	if len(rows) != 2 || strings.IndexFunc(rows[1], shape.IsRTL) >= 0 {
		t.Fatalf("test needs an English-only second row: %q", rows)
	}
	lines, store := sentences(t, strings.Join(rows, "\r\n")+"\r\n\r\nplain English\r\n", cols, 6)
	t.Log("\n" + strings.Join(lines, "\n"))
	if !strings.HasSuffix(lines[1], "ValidateOnStart") || len(lines[1]) != cols-3 {
		t.Errorf("continuation not right-to-left: %q", lines[1])
	}
	if got, ok := store.Restore(strings.TrimSpace(lines[1])); !ok || got != strings.TrimSpace(rows[1]) {
		t.Errorf("copied %q %v, want %q", got, ok, rows[1])
	}
	if lines[3] != "plain English" {
		t.Errorf("next paragraph changed: %q", lines[3])
	}
}

// An English paragraph is not broken up by a row that happens to start in Arabic.
func TestWrappedEnglishKeepsArabicWord(t *testing.T) {
	const cols = 40
	rows := wrapped("The greeting that people use most here سلام and it means peace in Arabic", cols, "")
	if !strings.HasPrefix(rows[1], "سلام") {
		t.Fatalf("test needs a row starting in Arabic: %q", rows)
	}
	lines, _ := sentences(t, strings.Join(rows, "\r\n")+"\r\n", cols, 4)
	if strings.HasPrefix(lines[1], " ") {
		t.Errorf("English paragraph split: %q", lines)
	}
}

// A short row ends its paragraph: the next one is not a continuation.
func TestShortRowsAreSeparateParagraphs(t *testing.T) {
	lines, _ := sentences(t, "تمام كده\r\nnpm run build\r\nمع السلامة\r\n", 60, 5)
	if lines[1] != "npm run build" {
		t.Errorf("separate row joined: %q", lines[1])
	}
}

// Rows entering scrollback, and those left behind on screen, agree.
func TestScrolledParagraphKeepsDirection(t *testing.T) {
	const cols = 82
	rows := wrapped(controller, cols, "   ")
	for _, chunks := range [][]string{
		{strings.Join(rows, "\r\n") + "\r\n\r\n\r\n\r\n"},          // in one burst
		{rows[0] + "\r\n\r\n\r\n", "\x1b[1;1H" + rows[1] + "\r\n"}, // the first row already gone
	} {
		var out bytes.Buffer
		e := NewInline(&out, cols, 3, 0)
		e.SetDirection(shape.Sentence)
		for _, c := range chunks {
			if _, err := e.Write([]byte(c)); err != nil {
				t.Fatal(err)
			}
		}
		if !strings.Contains(out.String(), ".(ValidateOnStart") {
			t.Errorf("continuation lost its direction: %q", out.String())
		}
	}
}

// Text being typed keeps the side its first word put it on, so the caret does
// not cross the screen in the middle of a sentence.
func TestTypingDoesNotFlipTheRow(t *testing.T) {
	var out bytes.Buffer
	e := NewInline(&out, 60, 4, 0)
	e.SetDirection(shape.Sentence)
	for _, r := range "> fix الزرار ده في الصفحة" {
		if _, err := e.Write([]byte(string(r))); err != nil {
			t.Fatal(err)
		}
		if line := screen(out.Bytes(), 60, 4)[0]; !strings.HasPrefix(line, ">") {
			t.Fatalf("row flipped while typing: %q", line)
		}
	}
	_, _ = e.Write([]byte("\r\n"))
	if line := screen(out.Bytes(), 60, 4)[0]; !right(line, 60) {
		t.Errorf("sent message not right-to-left: %q", line)
	}
}

func TestTableCellOpeningInEnglish(t *testing.T) {
	lines, _ := sentences(t, "│ CBOR مكتوب بالإيد     │ ok │\r\n", 40, 2)
	if !strings.HasSuffix(strings.Split(lines[0], "│")[1], "CBOR ") {
		t.Errorf("cell not right-to-left: %q", lines[0])
	}
}

// The rows of a Claude Code reply: paths in Arabic items run right to left, wrap
// with their paragraph and copy back exactly; English and code stay as sent.
func TestPathsInArabicReply(t *testing.T) {
	const cols = 60
	items := []string{
		"4. ارجع لـ Visual Studio ← View ← Team Explorer، وابعتلي صورة.",
		"- افتح Visual Studio ← View ← Team Explorer ← Pending Changes ← Excluded ← Promote.",
		"Settings ← General ← About",
		"cd D:\\Acme.Web; tf vc add Acme.Web.API /recursive",
		"bypass permissions on · ← 1 agent",
	}
	var rows []string
	for _, item := range items {
		rows = append(rows, wrapped(item, cols, "  ")...)
	}
	lines, store := sentences(t, strings.Join(rows, "\r\n\r\n")+"\r\n", cols, 2*len(rows)+2)
	lines2, _ := sentences(t, strings.Join(rows, "\r\n")+"\r\n", cols, len(rows)+2)
	t.Log("\n" + strings.Join(lines2, "\n"))
	for i, row := range rows {
		line := lines[2*i]
		if got, ok := store.Restore(strings.TrimSpace(line)); got != strings.TrimSpace(row) || !ok && strings.IndexFunc(row, shape.IsRTL) >= 0 {
			t.Errorf("copied %q, want %q", got, row)
		}
		if strings.IndexFunc(row, shape.IsRTL) < 0 && line != row {
			t.Errorf("row %q painted %q", row, line)
		}
	}
	all := strings.Join(lines2, "\n")
	for _, want := range []string{"Team Explorer ← View ← Visual Studio", items[2], items[3], items[4]} {
		if !strings.Contains(all, want) {
			t.Errorf("%q not on screen", want)
		}
	}
	// The second row of the wrapped path belongs to the Arabic paragraph.
	if i := len(wrapped(items[0], cols, "  ")) + 1; !right(lines2[i], cols) || !strings.Contains(lines2[i], "Promote ← Excluded") {
		t.Errorf("wrapped path painted %q", lines2[i])
	}
}
