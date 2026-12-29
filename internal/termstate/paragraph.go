package termstate

import (
	"strings"

	"github.com/Har2yQn78/rtlwrap/internal/shape"
	"github.com/Har2yQn78/rtlwrap/internal/vt10x"
)

const (
	// Programs wrap text a little short of the edge; Claude Code by one column.
	wrapSlack = 4
	// Enough to tell a paragraph's language.
	maxParagraph = 4096
)

// paragraph is a run of rows holding one wrapped piece of text. Its rows share a
// direction: judged alone, each would take whichever language it happens to
// start with, and one sentence would alternate between the two sides.
type paragraph struct {
	text   string
	indent int        // of its first row
	width  int        // columns used by its last row
	base   shape.Base // the direction painted, once part of it has scrolled away
	fixed  bool
}

// rowText is what paragraph detection needs to know about a row.
type rowText struct {
	text      string
	indent    int // columns before the text
	width     int // columns up to its end
	firstWord int // columns of the first word
	framed    bool
}

func readRow(cells []vt10x.Glyph) rowText {
	r := rowText{indent: -1}
	var sb strings.Builder
	inFirst := true
	for x, g := range cells {
		if g.Char == vt10x.WideTail {
			if r.width == x {
				r.width++
				if inFirst {
					r.firstWord++
				}
			}
			continue
		}
		if g.Char == 0 || g.Char == ' ' {
			if r.indent >= 0 {
				inFirst = false
				sb.WriteByte(' ')
			}
			continue
		}
		if r.indent < 0 {
			r.indent = x
		}
		if inFirst {
			r.firstWord++
		}
		r.framed = r.framed || g.Char >= 0x2500 && g.Char <= 0x257f
		r.width = x + 1
		sb.WriteRune(g.Char)
		sb.WriteString(g.Comb)
	}
	r.text = strings.TrimRight(sb.String(), " ")
	return r
}

// continuedBy reports whether r is the next row of p: the wrap that produced it
// is recognizable because its first word did not fit on the row above.
func (p *paragraph) continuedBy(r rowText, cols int) bool {
	if p.width >= cols {
		return true // wrapped by the terminal
	}
	return r.indent >= p.indent && !shape.StartsItem(r.text+" ") &&
		p.width+1+r.firstWord > cols-wrapSlack
}

// bases returns the direction of each row in scrolled, the rows that have just
// left the grid, followed by the grid's. The caller holds the vt lock.
func (e *Engine) bases(scrolled [][]vt10x.Glyph, cols, rows int) []shape.Base {
	bases := make([]shape.Base, len(scrolled)+rows)
	for i := range bases {
		bases[i] = shape.Auto
	}
	if e.direction == shape.FirstWord {
		return bases
	}
	typing := e.typingRow(cols, rows)

	p, first := e.above, 0
	if p != nil {
		p = &paragraph{}
		*p = *e.above
	}
	var above *paragraph // the state at the end of scrolled
	aboveOf := -1        // the first row of that paragraph
	finish := func(end int) {
		if p == nil {
			return
		}
		if !p.fixed {
			p.base = e.direction.Base(p.text)
		}
		if above != nil && aboveOf == first {
			above.base = p.base
			above.fixed = strings.IndexFunc(above.text, shape.IsRTL) >= 0
		}
		row := typing + len(scrolled)
		edited := typing >= 0 && row >= first && row < end && e.direction == shape.Sentence
		for i := first; i < end; i++ {
			if edited && i >= len(scrolled) {
				continue
			}
			bases[i] = p.base
		}
		p = nil
	}
	for i := range bases {
		var cells []vt10x.Glyph
		if i < len(scrolled) {
			cells = scrolled[i][:min(cols, len(scrolled[i]))]
		} else {
			cells = e.gridRow(i-len(scrolled), cols)
		}
		r := readRow(cells)
		switch {
		case r.text == "" || r.framed:
			finish(i)
			if r.framed { // not a table: its cells choose for themselves
				bases[i] = e.direction.Base(r.text)
			}
		case p != nil && p.continuedBy(r, cols):
			if len(p.text) < maxParagraph {
				p.text += " " + r.text
			}
			p.width = r.width
		default:
			finish(i)
			p, first = &paragraph{text: r.text, indent: r.indent, width: r.width}, i
		}
		if i == len(scrolled)-1 && p != nil {
			above = &paragraph{}
			*above = *p
			aboveOf = first
		}
	}
	finish(len(bases))
	if len(scrolled) > 0 {
		e.above = above
	}
	return bases
}

// typingRow returns the grid row being edited, or -1. Text keeps the side its
// first word put it on while it is typed; turning the row around once enough of
// it is Arabic would throw the caret across the screen mid-sentence.
func (e *Engine) typingRow(cols, rows int) int {
	if cur := e.vt.Cursor(); e.vt.CursorVisible() && cur.Y >= 0 && cur.Y < rows {
		return cur.Y
	}
	if !e.vt.CursorVisible() {
		if _, y, ok := e.drawnCaret(cols, rows); ok {
			return y
		}
	}
	return -1
}
