package shape

import (
	"os"
	"strings"

	"github.com/benoitkugler/textprocessing/fribidi"
)

// Shape reorders and Arabic-shapes s for a terminal with no bidi support.
// Base direction is auto-detected per line from the first strong character
// (fribidi.ON), so pure-LTR lines pass through unchanged.
//
// fribidi's one-shot transform assumes a single line, so we split on '\n'
// and shape each line independently.
func Shape(s string) string {
	return ShapeWithRTL(s, false)
}

// ShapeWithRTL forces an RTL base direction for lines containing RTL text.
// Lines without RTL characters retain their automatic direction.
func ShapeWithRTL(s string, forceRTL bool) string {
	if forceRTL {
		return ShapeIn(s, AllRTL)
	}
	return ShapeIn(s, FirstWord)
}

// ShapeIn is Shape with each line's direction chosen by d.
func ShapeIn(s string, d Direction) string {
	if s == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = shapeLine(line, d)
	}
	return strings.Join(lines, "\n")
}

func shapeLine(line string, d Direction) string {
	if line == "" {
		return line
	}
	vis, _, _, _ := LayoutUnmirrored([]rune(line), d.Base(line))
	MirrorForHost(vis)
	// fribidi inserts zero-width U+FEFF fillers where a lam-alef ligature
	// absorbed a character. They add a visible cell gap in some terminals and
	// carry no meaning for display, so strip them here (Shape doesn't need the
	// position map; ShapeRunes keeps the fillers for callers that do).
	return strings.ReplaceAll(string(vis), "\ufeff", "")
}

// ShapeRunes reorders and Arabic-shapes one line of logical-order runes,
// returning the visual runes and visualToLogical (visualToLogical[i] = logical
// index of visual rune i). Callers carrying per-cell attributes (termstate:
// colors, cursor) use the map to move them onto the reordered runes. Unlike
// Shape, the zero-width U+FEFF lam-alef fillers are kept — they hold the map 1:1
// with the input; skip FEFF runes at render.
//
// ponytail: no width/grapheme math. §4/§6 of the design doc call for
// rivo/uniseg (grapheme clustering) and mattn/go-runewidth (cell width); neither
// was built, so the precise math does not exist yet. Consequences (see
// docs/limitations.md): the termstate cursor can sit one cell off per lam-alef
// ligature to its left (visualX ignores the stripped U+FEFF fillers), and emoji
// / ZWJ / combining-mark widths are not exhaustively correct — visible cases
// pass, edge cases are unverified. Add a width.go backed by uniseg + runewidth
// when precise cursor/width math is needed (e.g. editing in an RTL input field).
func ShapeRunes(logical []rune) (visual []rune, visualToLogical []int) {
	vis, v2l, _ := ShapeRunesDir(logical)
	return vis, v2l
}

// ShapeRunesDir is ShapeRunes plus the paragraph base direction fribidi
// resolved for the line (rtl is true when the first strong character is RTL).
// Callers that lay the line out on a grid use it to right-align an RTL
// paragraph, which is where a bidi-aware renderer would put it.
func ShapeRunesDir(logical []rune) (visual []rune, visualToLogical []int, rtl bool) {
	visual, visualToLogical, rtl, _ = ShapeRunesLayout(logical)
	return
}

// ShapeRunesLayout also maps logical insertion boundaries to visual columns.
// A boundary maps to the cell after the preceding logical character in that
// character's direction: left of an RTL character, right of an LTR one. That is
// the cell where the next typed character is drawn, so a block cursor sits on
// empty space instead of covering the character just typed.
func ShapeRunesLayout(logical []rune) (visual []rune, visualToLogical []int, rtl bool, carets []int) {
	return ShapeRunesLayoutWithRTL(logical, false)
}

// ShapeRunesLayoutWithRTL applies an explicit RTL base to mixed-language rows,
// preserving the visual mapping used for colors, copying, and caret placement.
func ShapeRunesLayoutWithRTL(logical []rune, forceRTL bool) (visual []rune, visualToLogical []int, rtl bool, carets []int) {
	base := Auto
	if forceRTL {
		base = AllRTL.Base(string(logical))
	}
	visual, visualToLogical, rtl, carets = LayoutUnmirrored(logical, base)
	MirrorForHost(visual)
	return
}

// LayoutUnmirrored is ShapeRunesLayout in a given base direction, which also
// applies to a row without RTL text, and without the host's mirroring
// correction, for callers assembling one row from several independently shaped
// pieces. The host resolves mirroring over the whole row, so they must pass the
// assembled row to MirrorForHost.
func LayoutUnmirrored(logical []rune, base Base) (visual []rune, visualToLogical []int, rtl bool, carets []int) {
	if len(logical) == 0 {
		return nil, nil, false, []int{0}
	}
	hints := bidiHints(logical, base, false)
	vis, _ := fribidi.LogicalToVisual(fribidi.DefaultFlags, hints, &base)
	for x, li := range vis.VisualToLogical {
		if hints[li] != logical[li] {
			vis.Str[x] = logical[li]
		}
	}
	turnArrows(logical, &vis)
	carets = make([]int, len(logical)+1)
	for x, li := range vis.VisualToLogical {
		carets[li] = x
	}
	last := len(logical) - 1
	if vis.EmbeddingLevels[last]%2 == 1 {
		carets[len(logical)] = carets[last] - 1
	} else {
		carets[len(logical)] = carets[last] + 1
	}
	return vis.Str, vis.VisualToLogical, base.IsRtl(), carets
}

// MirrorForHost corrects a visual row for a host that mirrors punctuation itself.
//
// Warp releases up to autumn 2026 did not reorder RTL text but did mirror paired
// punctuation, by levels resolved from the already-visual bytes. Current ones
// (checked on v0.2026.11.18) paint every character as sent, so compensating
// would itself turn brackets around. RTLWRAP_PREMIRROR=1 restores it.
func MirrorForHost(visual []rune) {
	if os.Getenv("RTLWRAP_PREMIRROR") == "1" {
		preMirrorForWarp(visual)
	}
}

// Terminal programs draw spinners, charts, and animated dots with Braille
// patterns, which Unicode classifies as strong LTR. Codex, for example, animates
// dots in blank cells beside its prompt; a dot landing between "›" and typed
// Hebrew would flip the row to LTR for one frame and move the caret across the
// screen. Resolve them as neutral graphics, like box drawing. U+2500 is a
// non-mirrored, non-joining ON character, so it changes only the bidi class.
func isBraille(r rune) bool { return r >= 0x2800 && r <= 0x28ff }

func preMirrorForWarp(visual []rune) {
	types := make([]fribidi.CharType, len(visual))
	brackets := make([]fribidi.BracketType, len(visual))
	for i, r := range visual {
		types[i] = fribidi.GetBidiType(r)
		brackets[i] = fribidi.GetBracket(r)
	}
	base := fribidi.ParType(fribidi.ON)
	levels, _ := fribidi.GetParEmbeddingLevels(types, brackets, &base)
	fribidi.Shape(fribidi.ShapeMirroring, levels, nil, visual)
}
