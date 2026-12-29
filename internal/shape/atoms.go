package shape

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/benoitkugler/textprocessing/fribidi"
)

// The Unicode algorithm orders the parts of a number separately once it follows
// an Arabic letter, so 20-30 is displayed 30-20, 2026-12-24 as 24-12-2026, 100%
// as %100; and the punctuation at the edge of a code token leaves it, so foo()
// is displayed ()foo and /usr/bin as usr/bin/. That is standard, and wrong for
// what terminal programs print. bidiHints makes each such token one unit.
const (
	arabicNumber = '٠' // a unit ordered like a number: left to right, among RTL text
	latinLetter  = 'a' // a unit ordered like a Latin word
	arabicMark   = '؛' // ordered like an Arabic word, without joining its neighbours
)

const (
	digits = `[0-9\x{0660}-\x{0669}\x{06f0}-\x{06f9}]`
	sign   = `[-+−±~≈#$€£]`
	number = `(?:` + sign + `{1,2})?` + digits + `(?:[-.,:/_×*+=%°$€£~^–<>٫٬٪]*` + digits + `)*[%٪°$€£+]*`
)

var (
	numbers = regexp.MustCompile(
		// international phone numbers, grouped by spaces
		`\+` + digits + `{1,3}(?:[ -]\(?` + digits + `{2,}\)?)+` +
			// comparisons and arithmetic, spaced or not
			`|(?:(?:[<>!=]=|[<>≤≥≠]) ?)?` + number + `(?: (?:[<>!=]=|[-−+×*/=<>≤≥≠≈]) ` + number + `)*`)
	numberAlone = regexp.MustCompile(`^` + number)
	boxRun      = regexp.MustCompile(`[\x{2500}-\x{257f}]{2,}`)
	spacedDash  = regexp.MustCompile(` [-−] `)
)

// bidiHints returns logical with characters replaced, one for one, by ones whose
// bidi class gives the wanted order. Only the ordering may be taken from the
// result: callers put the original characters back wherever it differs. base
// overrides the paragraph direction the text itself implies. visual
// says the text is already in visual order, being turned back.
func bidiHints(logical []rune, base Base, visual bool) []rune {
	out := append([]rune(nil), logical...)
	first, anyRTL := byte(0), false
	for _, r := range logical {
		if first = strong(r); first != 0 {
			break
		}
	}
	rtlBase := base == RTL || first == 'A' && base == Auto
	for i, r := range logical {
		anyRTL = anyRTL || IsRTL(r)
		if isBraille(r) {
			out[i] = '─'
		}
	}
	if !anyRTL && base != RTL {
		return out
	}
	for start := 0; start < len(logical); {
		if logical[start] == ' ' {
			start++
			continue
		}
		end := start
		for end < len(logical) && logical[end] != ' ' {
			end++
		}
		start += proclitic(logical[start:end])
		if from, to := codeToken(logical[start:end]); to > from {
			// A quotation holding RTL text is not part of the word at its edge.
			if n := count(logical[start+from:start+to], '"'); n == 1 {
				if logical[start+from] == '"' && quotesRTL(logical[start+from+1:], 1) {
					from++
				} else if logical[start+to-1] == '"' && quotesRTL(logical[:start+to-1], -1) {
					to--
				}
			}
			for i := start + from; i < start+to; i++ {
				if strong(logical[i]) == 0 && !isBraille(logical[i]) {
					out[i] = latinLetter
				}
			}
		}
		start = end
	}
	if rtlBase || first == 'R' && base == Auto {
		separateSteps(logical, out)
	}

	// Rune offsets of the byte offsets regexp reports.
	text := string(out)
	at := make(map[int]int, len(out)+1)
	n := 0
	for b := range text {
		at[b] = n
		n++
	}
	at[len(text)] = n
	for _, m := range boxRun.FindAllStringIndex(text, -1) {
		if i, j := at[m[0]], at[m[1]]; arabicContext(out, i, j, rtlBase, visual) {
			for k := i; k < j; k++ {
				out[k] = arabicNumber
			}
		}
	}
	for pos := 0; pos < len(text); {
		m := numbers.FindStringIndex(text[pos:])
		if m == nil {
			break
		}
		from, to := pos+m[0], pos+m[1]
		// A spaced dash separates items unless it belongs to a calculation.
		if s := text[from:to]; spacedDash.MatchString(s) && !strings.Contains(s, "=") {
			if alone := numberAlone.FindString(s); alone != "" {
				to = from + len(alone)
			}
		}
		i, j := at[from], at[to]
		pos = to
		// A sign belongs to the number only at the start of a word.
		for i < j && i > 0 && !unicode.IsDigit(out[i]) && !strings.ContainsRune(" ([{«\"'،:│|", out[i-1]) && !afterProclitic(out[:i]) {
			i++
		}
		if arabicContext(out, i, j, rtlBase, visual) {
			for k := i; k < j; k++ {
				out[k] = arabicNumber
			}
		}
	}
	return out
}

// Arabic writes "and", "in", "the" and the like attached to the next word, which
// may be code or a number: و/usr/bin, بـ--flag, و+20.
var proclitics = regexp.MustCompile(`^[وف]?(?:[بلك]|ال|[بك]ال|لل)?ـ?$`)

// proclitic returns the length of such a prefix of word, or 0.
func proclitic(word []rune) int {
	n := 0
	for n < len(word) && IsRTL(word[n]) {
		n++
	}
	if n < len(word) && proclitics.MatchString(string(word[:n])) {
		return n
	}
	return 0
}

func afterProclitic(before []rune) bool {
	n := len(before)
	for n > 0 && IsRTL(before[n-1]) {
		n--
	}
	return n < len(before) && (n == 0 || before[n-1] == ' ' || before[n-1] == '(') && proclitics.MatchString(string(before[n:]))
}

// arabicContext reports whether a number at [i, j) is ordered as Arabic text.
// Elsewhere the standard rules already keep it together.
func arabicContext(s []rune, i, j int, rtlBase, visual bool) bool {
	before, after := byte(0), byte(0)
	for k := i - 1; k >= 0 && before == 0; k-- {
		before = strong(s[k])
	}
	if !visual {
		return before == 'A' || before == 0 && rtlBase
	}
	for k := j; k < len(s) && after == 0; k++ {
		after = strong(s[k])
	}
	return before == 'A' || after == 'A'
}

// strong classifies a strong character: L, R (Hebrew) or A (Arabic), else 0.
func strong(r rune) byte {
	switch fribidi.GetBidiType(r) {
	case fribidi.LTR:
		if !isBraille(r) {
			return 'L'
		}
	case fribidi.RTL:
		return 'R'
	case fribidi.AL:
		return 'A'
	}
	return 0
}

// codeToken finds the part of a word that is code or a Latin name, leaving out
// the sentence punctuation around it.
func codeToken(word []rune) (from, to int) {
	latin := false
	for _, r := range word {
		switch strong(r) {
		case 'L':
			latin = true
		case 'R', 'A':
			return 0, 0
		}
	}
	if !latin {
		return 0, 0
	}
	from, to = 0, len(word)
	for to > from && strings.ContainsRune(".,:;!?…،؛؟│|", word[to-1]) {
		to--
	}
	for from < to && strings.ContainsRune("،؛؟", word[from]) { // in visual order
		from++
	}
	for changed := true; changed && to > from; {
		changed = false
		if c := closing(word[from]); c != 0 && count(word[from:to], word[from]) > count(word[from:to], c) {
			from++
			changed = true
		} else if o := opening(word[to-1]); o != 0 && count(word[from:to], word[to-1]) > count(word[from:to], o) {
			to--
			changed = true
		}
	}
	for to > from && strings.ContainsRune(".,:;!?…،؛؟", word[to-1]) {
		to--
	}
	return from, to
}

// quotesRTL reports whether the quotation at the start of s, or at its end when
// step is -1, holds RTL text.
func quotesRTL(s []rune, step int) bool {
	i := 0
	if step < 0 {
		i = len(s) - 1
	}
	for ; i >= 0 && i < len(s) && s[i] != '"'; i += step {
		if IsRTL(s[i]) {
			return true
		}
	}
	return false
}

func closing(r rune) rune { return pair(r, "([{<«“", ")]}>»”") }
func opening(r rune) rune { return pair(r, ")]}>»”", "([{<«“") }

func pair(r rune, from, to string) rune {
	for i, f := range []rune(from) {
		if f == r {
			return []rune(to)[i]
		}
	}
	return 0
}

func count(s []rune, r rune) (n int) {
	for _, c := range s {
		if c == r {
			n++
		}
	}
	return n
}

const leftArrows = "←⬅⇐⟵⟸"

// separateSteps makes the left arrows of a right-to-left row separate what they
// stand between, as in "افتح Settings ← General ← About". An arrow is neutral to
// the Unicode algorithm, so between Latin names it joins them into one
// left-to-right phrase and points from each step back at the previous one.
//
// Only an arrow standing alone between spaces is a step. A row that also shows
// another arrow is naming directions or keys, and is left as it is, and so is
// an English sentence that is right-to-left only for opening with an Arabic word.
func separateSteps(logical, out []rune) {
	for _, r := range logical {
		if strings.ContainsRune("→↑↓↔➡⬆⬇⇒⟶⟹", r) {
			return
		}
	}
	if !strings.ContainsAny(string(logical), leftArrows) || englishProse(string(logical)) {
		return
	}
	n := len(logical)
	for i, r := range logical {
		if !strings.ContainsRune(leftArrows, r) || i > 0 && logical[i-1] != ' ' || i+1 < n && logical[i+1] != ' ' {
			continue
		}
		out[i] = arabicMark

		// The phrase used to hold the edges of a step in place: the number in
		// "23 files" and the dots of "Save As...".
		j := i + 1
		for j < n && logical[j] == ' ' {
			j++
		}
		k := j
		for k < n && (unicode.IsDigit(logical[k]) || k > j && strings.ContainsRune(" .,:/-%", logical[k])) {
			k++
		}
		if k > j && k < n && strong(logical[k]) == 'L' {
			for ; j < k; j++ {
				out[j] = latinLetter
			}
		}
		end := i
		for end > 0 && logical[end-1] == ' ' {
			end--
		}
		dots := end
		for dots > 0 && strings.ContainsRune(".…!?", logical[dots-1]) {
			dots--
		}
		if dots > 0 && strong(out[dots-1]) == 'L' {
			for ; dots < end; dots++ {
				out[dots] = latinLetter
			}
		}
	}
}

// englishProse reports whether row is mostly an English sentence. Names of menus
// and files hold an odd "to" or "from", a sentence several such words.
func englishProse(row string) bool {
	rtl, latin, english := 0, 0, map[string]bool{}
	for _, word := range strings.Fields(row) {
		word = strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) })
		if englishWords[word] {
			english[strings.ToLower(word)] = true
		}
		switch wordScript(word) {
		case 'R':
			rtl++
		case 'L':
			latin++
		}
	}
	return len(english) >= 3 && latin > rtl
}

// Unicode mirrors brackets but not arrows: in right-to-left text the step after
// "→" is on its left, and the arrow would point back at the previous one.
var forward = map[rune]rune{
	'→': '←', '⇒': '⇐', '⟶': '⟵', '⟹': '⟸', '➡': '⬅', '➜': '←', '➔': '←', '➝': '←', '➞': '←',
	'▸': '◂', '►': '◄', '↳': '↲', '⎿': '⏌',
}

// turnArrows flips the forward arrows of vis that sit in right-to-left text. A
// row that also shows another arrow is naming directions or keys, so its arrows
// are left as they are, and so is an arrow that punctuation follows: it is the
// sign itself, as in "(→)", and leads nowhere.
func turnArrows(logical []rune, vis *fribidi.Visual) {
	for _, r := range logical {
		if strings.ContainsRune("←↑↓⬅⬆⬇", r) {
			return
		}
	}
	for x, li := range vis.VisualToLogical {
		if li+1 < len(logical) && strings.ContainsRune(".,:;!?…،؛؟)]}»”\"'", logical[li+1]) {
			continue
		}
		if to, ok := forward[logical[li]]; ok && vis.EmbeddingLevels[li]%2 == 1 {
			vis.Str[x] = to
		}
	}
}
