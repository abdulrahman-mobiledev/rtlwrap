package vt10x

import (
	"unicode"

	"golang.org/x/text/width"
)

// WideTail fills the second cell of a double-width character.
const WideTail rune = -1

// IsZeroWidth reports whether r modifies the preceding character instead of
// occupying a cell: combining marks, variation selectors, joiners, bidi marks.
func IsZeroWidth(r rune) bool {
	if r < 0x300 {
		return false
	}
	switch {
	case r >= 0x200b && r <= 0x200f, r >= 0x202a && r <= 0x202e,
		r >= 0x2060 && r <= 0x2069, r == 0xfeff, r >= 0xe0020 && r <= 0xe007f:
		return true
	}
	return unicode.In(r, unicode.Mn, unicode.Me)
}

func isWide(r rune) bool {
	if r < 0x1100 {
		return false
	}
	if r >= 0x1fa70 && r <= 0x1faff || isRegional(r) { // newer than x/text's tables
		return true
	}
	k := width.LookupRune(r).Kind()
	return k == width.EastAsianWide || k == width.EastAsianFullwidth
}

func isRegional(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

const maxComb = 64 // bytes; bounds a stream of nothing but combining marks

// joinPrevious attaches c to the character before the cursor when the two form
// one glyph, and reports whether it did.
func (t *State) joinPrevious(c rune) bool {
	zero := IsZeroWidth(c)
	if !zero && c < 0x1100 {
		return false
	}
	x, y := t.cur.X-1, t.cur.Y
	if t.cur.State&cursorWrapNext != 0 {
		x = t.cur.X
	}
	if x > 0 && t.lines[y][x].Char == WideTail {
		x--
	}
	if x < 0 {
		return zero // nothing to modify
	}
	g := &t.lines[y][x]
	comb := []rune(g.Comb)
	joined := len(comb) > 0 && comb[len(comb)-1] == 0x200d && isWide(c) ||
		c >= 0x1f3fb && c <= 0x1f3ff && isWide(g.Char) ||
		isRegional(c) && isRegional(g.Char) && len(comb) == 0
	if !zero && !joined {
		return false
	}
	t.changed |= ChangedScreen
	t.dirty[y] = true
	if len(g.Comb) < maxComb {
		g.Comb += string(c)
	}
	// VS16 asks for emoji presentation, which is two cells wide.
	if c == 0xfe0f && !isWide(g.Char) && x+1 < t.cols && t.cur.X == x+1 && t.lines[y][x+1].Char != WideTail {
		t.setChar(WideTail, &t.cur.Attr, x+1, y)
		if x+2 < t.cols {
			t.moveTo(x+2, y)
		} else {
			t.cur.State |= cursorWrapNext
		}
	}
	return true
}

// splitWide blanks the other half of a double-width character when the cell at
// (x, y) is about to be overwritten.
func (t *State) splitWide(x, y int) {
	line := t.lines[y]
	if line[x].Char == WideTail && x > 0 {
		line[x-1].Char, line[x-1].Comb = ' ', ""
	}
	if x+1 < len(line) && line[x+1].Char == WideTail {
		line[x+1].Char = ' '
	}
}
