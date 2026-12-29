package termstate

import (
	"github.com/Har2yQn78/rtlwrap/internal/shape"
)

const filler = '\ufeff'

// rowLayout is the visual arrangement of one terminal row.
type rowLayout struct {
	visual    []rune
	toLogical []int       // logical index per visual rune, -1 for an added blank
	blank     map[int]int // logical index whose attributes an added blank takes
	rtl       bool        // the row is an RTL paragraph
	endRTL    bool        // the last logical rune is RTL
	mirrored  bool        // the columns of a table run from right to left
}

// layoutRow shapes and reorders a row. A table row is not a sentence: ordering
// it as one swaps its columns, moves it to the right edge, and lets every
// lam-alef ligature shorten it, each row differently. Its separators therefore
// stay in place and each cell is laid out as its own paragraph, in a direction
// chosen by policy. Any other row is part of a paragraph whose direction is base.
// frame holds the column lines of a row of a right-to-left table, else nil.
func layoutRow(logical []rune, policy shape.Direction, base shape.Base, frame []int) rowLayout {
	l := rowLayout{blank: map[int]int{}}
	if frame != nil {
		l.mirror(logical, policy, frame)
		shape.MirrorForHost(l.visual)
		return l
	}
	seps := shape.TableSeparators(logical)
	if seps == nil {
		// The branches of a tree line up between rows, so they stay in place too.
		n := shape.TreePrefix(logical)
		for i := 0; i < n; i++ {
			l.visual = append(l.visual, logical[i])
			l.toLogical = append(l.toLogical, i)
		}
		if n > 0 && policy != shape.AllRTL {
			base = shape.Auto
		}
		l.rtl = l.add(logical[n:], n, base) && n == 0
	} else {
		start := 0
		for _, sep := range append(seps, len(logical)) {
			l.addCell(logical[start:sep], start, policy)
			if sep < len(logical) {
				l.visual = append(l.visual, logical[sep])
				l.toLogical = append(l.toLogical, sep)
				l.endRTL = false
			}
			start = sep + 1
		}
	}
	shape.MirrorForHost(l.visual)
	return l
}

// mirror lays out a table row with its first column at the right. Every cell
// keeps its width, so the lines of all rows still meet.
func (l *rowLayout) mirror(logical []rune, policy shape.Direction, frame []int) {
	l.mirrored = true
	keep := func(from, to int) {
		for i := from; i < to; i++ {
			l.visual = append(l.visual, logical[i])
			l.toLogical = append(l.toLogical, i)
		}
	}
	line := func(i int) {
		r := logical[i]
		if m, ok := mirroredLines[r]; ok {
			r = m
		}
		l.visual = append(l.visual, r)
		l.toLogical = append(l.toLogical, i)
	}
	last := len(frame) - 1
	keep(0, frame[0])
	line(frame[last])
	for k := last; k > 0; k-- {
		l.addCell(logical[frame[k-1]+1:frame[k]], frame[k-1]+1, policy)
		line(frame[k-1])
	}
	keep(frame[last]+1, len(logical))
}

// add appends one paragraph and reports whether its base direction is RTL.
func (l *rowLayout) add(logical []rune, offset int, base shape.Base) bool {
	vis, v2l, rtl, carets := shape.LayoutUnmirrored(logical, base)
	l.visual = append(l.visual, vis...)
	for _, li := range v2l {
		l.toLogical = append(l.toLogical, offset+li)
	}
	n := len(logical)
	l.endRTL = n > 0 && carets[n] < carets[n-1]
	return rtl
}

// addCell appends a table cell at its full width: blanks replace the columns
// lost to ligatures, on the side where the text ends.
func (l *rowLayout) addCell(logical []rune, offset int, policy shape.Direction) {
	if len(logical) == 0 {
		return
	}
	var cell rowLayout
	rtl := cell.add(logical, offset, policy.Base(string(logical)))
	l.endRTL = cell.endRTL
	lost := 0
	for _, r := range cell.visual {
		if r == filler {
			lost++
		}
	}
	blanks := func() {
		for i := 0; i < lost; i++ {
			l.blank[len(l.visual)] = offset + len(logical) - 1
			l.visual = append(l.visual, ' ')
			l.toLogical = append(l.toLogical, -1)
		}
	}
	if rtl {
		blanks()
	}
	l.visual = append(l.visual, cell.visual...)
	l.toLogical = append(l.toLogical, cell.toLogical...)
	if !rtl {
		blanks()
	}
}

// comb returns the zero-width characters painted with visual rune i. A lam-alef
// ligature also carries those of the lam it absorbed.
func (l *rowLayout) comb(i int, combs []string) string {
	li := l.toLogical[i]
	if li > 0 && shape.IsLamAlef(l.visual[i]) {
		return combs[li-1] + combs[li]
	}
	return combs[li]
}

// withCombs expands the layout to the exact text on both sides, zero-width
// characters included, for restoring copied text.
func (l *rowLayout) withCombs(logical []rune, combs []string) ([]rune, []rune, []int) {
	plain := true
	for i := range logical {
		if combs[i] != "" {
			plain = false
			break
		}
	}
	if plain {
		return logical, l.visual, l.toLogical
	}
	var text []rune
	pos := make([]int, len(logical))
	for i, r := range logical {
		pos[i] = len(text)
		text = append(text, r)
		text = append(text, []rune(combs[i])...)
	}
	var visual []rune
	var toLogical []int
	marks := func(li int) {
		for k, r := range []rune(combs[li]) {
			visual = append(visual, r)
			toLogical = append(toLogical, pos[li]+1+k)
		}
	}
	for i, r := range l.visual {
		li := l.toLogical[i]
		visual = append(visual, r)
		if li < 0 {
			toLogical = append(toLogical, -1)
			continue
		}
		toLogical = append(toLogical, pos[li])
		if r == filler {
			continue
		}
		if li > 0 && shape.IsLamAlef(r) {
			marks(li - 1)
		}
		marks(li)
	}
	return text, visual, toLogical
}

// rowCarets maps a row's logical insertion boundaries to visual columns.
type rowCarets struct {
	cells []int // by logical cell, the whole row
	chars []int // by character of the used text, plus its end
	start []int // first cell of each of those
}

// caret describes a cursor at logical cell x. It counts characters, because an
// arrow key moves over a whole double-width character.
func (c rowCarets) caret(x int) *Caret {
	i := len(c.start) - 1
	for i > 0 && c.start[i] > x {
		i--
	}
	return &Caret{Map: c.chars, X: i}
}

// carets places each boundary on the character after it, and the last one where
// the next character would go.
func (l *rowLayout) carets(at, starts, widths []int, cols int) rowCarets {
	used := 0
	where := make(map[int]int, len(l.toLogical))
	for i, li := range l.toLogical {
		if li >= 0 {
			where[li] = i
			used = max(used, li+1)
		}
	}
	c := rowCarets{cells: make([]int, cols+1), chars: make([]int, used+1), start: make([]int, used+1)}
	for x := range c.cells {
		c.cells[x] = x // past the text: the cursor can sit there
	}
	for li := 0; li < used; li++ {
		i := where[li]
		if l.visual[i] == filler {
			i = where[li+1] // an absorbed lam is on its ligature
		}
		c.chars[li], c.start[li] = at[i], starts[li]
		for x := starts[li]; x < starts[li]+widths[li]; x++ {
			c.cells[x] = at[i]
		}
	}
	end := 0
	if used > 0 {
		end = c.chars[used-1]
	}
	for i, li := range l.toLogical {
		if l.visual[i] == filler {
			c.chars[li+1] = insideGlyph
		}
	}
	if used > 0 {
		last := used - 1
		c.start[used] = starts[last] + widths[last]
		c.chars[used] = end + widths[last]
		if l.endRTL {
			c.chars[used] = end - 1
		}
		if l.mirrored {
			c.chars[used] = c.start[used]
		}
		c.cells[c.start[used]] = c.chars[used]
	}
	return c
}
