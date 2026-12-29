package shape

import (
	"strings"
	"unicode"

	"github.com/benoitkugler/textprocessing/fribidi"
	"golang.org/x/text/unicode/norm"
)

// IsShaped reports whether r is an Arabic presentation form. Programs write
// ordinary letters, so its presence shows the text is a shaper's output and is
// in visual order.
func IsShaped(r rune) bool {
	return r >= 0xfb50 && r <= 0xfdff || r >= 0xfe80 && r <= 0xfefc
}

// Unshape recovers the logical text of one visual line without knowing the row
// it came from. Reordering is close to its own inverse, so this is exact for
// plain Arabic and for simple mixed text; a line mixing directions can have
// come from either base direction, and then the likelier one is assumed.
func Unshape(line string) string {
	row := []rune(line)
	MirrorForHost(row) // its own inverse
	seps := TableSeparators(row)
	if seps == nil {
		return unshapeSpan(row)
	}
	var sb strings.Builder
	start := 0
	for _, sep := range append(seps, len(row)) {
		sb.WriteString(unshapeSpan(row[start:sep]))
		if sep < len(row) {
			sb.WriteRune(row[sep])
		}
		start = sep + 1
	}
	return sb.String()
}

func unshapeSpan(visual []rune) string {
	var bases []rune
	var marks [][]rune
	for _, r := range visual {
		if len(bases) > 0 && unicode.In(r, unicode.Mn, unicode.Me) {
			marks[len(marks)-1] = append(marks[len(marks)-1], r)
			continue
		}
		bases = append(bases, r)
		marks = append(marks, nil)
	}
	if len(bases) == 0 {
		return ""
	}
	base := guessBase(bases)
	hints := bidiHints(bases, base, true)
	// Mirroring only: joining and ligatures must not be applied again.
	vis, _ := fribidi.LogicalToVisual(fribidi.DefaultFlags&^(fribidi.ShapeArabPres|fribidi.ShapeArabLiga), hints, &base)
	var sb strings.Builder
	for x, i := range vis.VisualToLogical {
		r := vis.Str[x]
		if hints[i] != bases[i] {
			r = bases[i]
		}
		if IsShaped(r) {
			sb.WriteString(norm.NFKC.String(string(r)))
		} else {
			sb.WriteRune(r)
		}
		sb.WriteString(string(marks[i]))
	}
	return sb.String()
}

// guessBase infers the base direction of a visual line. Only an RTL paragraph
// has an RTL character at the left, and an LTR one has an LTR character there.
// The end of an RTL paragraph can be one too; then the wide left margin of a
// right-aligned row decides.
func guessBase(visual []rune) fribidi.ParType {
	first, last, indent := 0, 0, 0 // 1 LTR, 2 RTL
	for i, r := range visual {
		if r == ' ' && indent == i {
			indent++
		}
		d := 0
		if IsRTL(r) {
			d = 2
		} else if fribidi.GetBidiType(r) == fribidi.LTR {
			d = 1
		}
		if d != 0 {
			if first == 0 {
				first = d
			}
			last = d
		}
	}
	if first == 2 || last == 2 && indent > 4 {
		return fribidi.ParType(fribidi.RTL)
	}
	return fribidi.ParType(fribidi.LTR)
}
