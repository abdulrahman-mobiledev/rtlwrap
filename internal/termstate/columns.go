package termstate

import (
	"fmt"
	"strings"

	"github.com/Har2yQn78/rtlwrap/internal/shape"
	"github.com/Har2yQn78/rtlwrap/internal/vt10x"
)

const (
	topLeft, topRight       = "┌╔┏╭", "┐╗┓╮"
	middleLeft, middleRight = "├╠┣╟╞", "┤╣┫╢╡"
	bottomLeft, bottomRight = "└╚┗╰", "┘╝┛╯"
	verticals               = "│┃║"
	horizontals             = "─━═"

	maxTables = 256
)

var mirroredLines = func() map[rune]rune {
	m := map[rune]rune{}
	for _, p := range [][2]string{{topLeft, topRight}, {middleLeft, middleRight}, {bottomLeft, bottomRight}} {
		right := []rune(p[1])
		for i, l := range []rune(p[0]) {
			m[l], m[right[i]] = right[i], l
		}
	}
	return m
}()

// drawnTable is a run of rows drawn as one table. Its direction holds for all of
// them, also while it is still being written or partly out of sight: a row
// mirrored on its own would not fit its neighbours.
type drawnTable struct {
	frame []int // columns of its vertical lines
	rtl   bool
	known bool // the direction has been painted, and cannot change any more
	first int
	rows  []tableRow
}

type tableRow struct {
	kind  byte // 't'op, 'm'iddle or 'b'ottom line, 'c'ontent; 0 for other rows
	lines []int
	cells []vt10x.Glyph
}

// readTableRow recognizes a row that a table can be made of, end to end.
func readTableRow(cells []vt10x.Glyph) tableRow {
	first, last := -1, -1
	for x, g := range cells {
		if g.Char != 0 && g.Char != ' ' {
			if first < 0 {
				if g.Char < 0x2500 || g.Char > 0x257f {
					return tableRow{}
				}
				first = x
			}
			last = x
		}
	}
	if first < 0 || first == last {
		return tableRow{}
	}
	r := tableRow{cells: cells}
	left, right := cells[first].Char, cells[last].Char
	for _, k := range []struct {
		kind        byte
		left, right string
	}{{'t', topLeft, topRight}, {'m', middleLeft, middleRight}, {'b', bottomLeft, bottomRight}, {'c', verticals, verticals}} {
		if strings.ContainsRune(k.left, left) && strings.ContainsRune(k.right, right) {
			r.kind = k.kind
		}
	}
	if r.kind == 0 {
		return tableRow{}
	}
	for x := first; x <= last; x++ {
		c := cells[x].Char
		switch {
		case r.kind == 'c':
			if strings.ContainsRune(verticals, c) {
				r.lines = append(r.lines, x)
			}
		case c < 0x2500 || c > 0x257f:
			return tableRow{} // the title of a box
		case !strings.ContainsRune(horizontals, c):
			r.lines = append(r.lines, x)
		}
	}
	return r
}

// fits reports whether the row has the vertical lines of frame, and no others
// unless they are part of a cell's text.
func (r tableRow) fits(frame []int) bool {
	if r.kind != 'c' && len(r.lines) != len(frame) ||
		r.lines[0] != frame[0] || r.lines[len(r.lines)-1] != frame[len(frame)-1] {
		return false
	}
	i := 0
	for _, x := range r.lines {
		if i < len(frame) && x == frame[i] {
			i++
		}
	}
	return i == len(frame)
}

// frames returns, for each row that belongs to a right-to-left table, the
// columns of the table's vertical lines, and nil for the rest. Rows are those of
// bases. The caller holds the vt lock.
func (e *Engine) frames(scrolled [][]vt10x.Glyph, cols, rows int) [][]int {
	frames := make([][]int, len(scrolled)+rows)
	if e.direction == shape.FirstWord {
		return frames
	}
	var t, above *drawnTable
	finish := func() {
		if t == nil {
			return
		}
		e.decide(t)
		if t.rtl {
			for i, r := range t.rows {
				if r.fits(t.frame) {
					frames[t.first+i] = t.frame
				}
			}
		}
		t = nil
	}
	for i := range frames {
		var cells []vt10x.Glyph
		if i < len(scrolled) {
			cells = scrolled[i][:min(cols, len(scrolled[i]))]
		} else {
			cells = e.gridRow(i-len(scrolled), cols)
		}
		r := readTableRow(cells)
		if r.kind == 0 || r.kind == 't' {
			finish()
		}
		switch {
		case r.kind == 't':
			t = &drawnTable{first: i}
		case r.kind != 0 && t == nil && i == 0: // the rest of one begun above
			t = &drawnTable{}
			if e.aboveTable != nil {
				*t = *e.aboveTable
			}
		}
		if t != nil {
			t.rows = append(t.rows, r)
		}
		if i == len(scrolled)-1 && r.kind != 'b' {
			above = t
		}
		if r.kind == 'b' {
			finish()
		}
	}
	finish()
	if len(scrolled) > 0 {
		e.aboveTable = nil
		if above != nil && above.frame != nil {
			e.aboveTable = &drawnTable{frame: above.frame, rtl: above.rtl, known: above.known}
		}
	}
	return frames
}

// decide settles the direction of t from its header. A table whose header is out
// of sight takes the direction of the last one drawn with the same columns, and
// failing that its visible cells decide.
func (e *Engine) decide(t *drawnTable) {
	if t.known {
		return
	}
	headed := t.frame != nil || t.rows[0].kind == 't'
	for _, r := range t.rows {
		if t.frame == nil && r.kind != 'c' {
			t.frame = r.lines
		}
	}
	if len(t.frame) < 3 { // a box, or nothing to tell the columns by
		return
	}
	for _, r := range t.rows {
		if !r.fits(t.frame) { // merged cells, or not a table after all
			t.known = true
			return
		}
	}

	header := make([]string, len(t.frame)-1)
	var body []string
	inHeader := headed
	for i, r := range t.rows {
		if r.kind == 'm' {
			inHeader = false
		}
		if r.kind != 'c' {
			continue
		}
		t.known = true
		for k := range header {
			text := cellText(t.rows[i].cells[t.frame[k]+1 : t.frame[k+1]])
			if inHeader {
				header[k] += " " + text
			} else {
				body = append(body, text)
			}
		}
	}
	key := fmt.Sprint(t.frame)
	if !headed {
		if rtl, ok := e.tables[key]; ok {
			t.rtl = rtl
			return
		}
	}
	if e.direction == shape.AllRTL {
		t.rtl = strings.IndexFunc(strings.Join(append(header, body...), " "), shape.IsRTL) >= 0
	} else {
		t.rtl = shape.TableRTL(header, body)
	}
	if headed && t.known {
		if e.tables == nil || len(e.tables) >= maxTables {
			e.tables = map[string]bool{}
		}
		e.tables[key] = t.rtl
	}
}

func cellText(cells []vt10x.Glyph) string {
	var sb strings.Builder
	for _, g := range cells {
		switch g.Char {
		case vt10x.WideTail:
		case 0:
			sb.WriteByte(' ')
		default:
			sb.WriteRune(g.Char)
		}
	}
	return strings.TrimSpace(sb.String())
}

// characters converts the columns in frame to indices of the characters starting
// there, or returns nil if one has none.
func characters(frame, starts []int) []int {
	if frame == nil {
		return nil
	}
	var at []int
	for i, x := range starts {
		if len(at) < len(frame) && x == frame[len(at)] {
			at = append(at, i)
		}
	}
	if len(at) < len(frame) {
		return nil
	}
	return at
}
