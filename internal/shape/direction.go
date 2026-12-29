package shape

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/benoitkugler/textprocessing/fribidi"
)

// Direction is the policy choosing the base direction of text holding RTL
// characters. Text without any is always left-to-right.
type Direction int

const (
	FirstWord Direction = iota // the first strong character decides
	Sentence                   // the language of the sentence decides
	AllRTL                     // always right-to-left
)

// Base is the direction one row is laid out in.
type Base = fribidi.ParType

const (
	Auto = Base(fribidi.ON) // from the row's first strong character
	LTR  = Base(fribidi.LTR)
	RTL  = Base(fribidi.RTL)
)

// Base returns the direction of text, a whole paragraph, under policy d.
func (d Direction) Base(text string) Base {
	if d == FirstWord || strings.IndexFunc(text, IsRTL) < 0 {
		return Auto
	}
	if d == AllRTL || SentenceRTL(text) {
		return RTL
	}
	return LTR
}

var (
	listMarker = regexp.MustCompile(`^\s*(?:[-*+•●◦○▪‣⏺⎿✻✳☐☒✔✓✗❯›>]|[0-9]{1,3}[.)]|[A-Za-z][.)])(?:\s+|$)`)

	// Rows of code, diffs and listings, whose left edge carries meaning.
	listing = regexp.MustCompile(`^\s*(?:` +
		`[0-9]+\s*[-+]\s|[0-9]+\s{2,}` + // numbered source, diffs
		`|[0-9a-f]{7,40}\s` + // git log --oneline
		`|[-dlbcps][-rwxsStT]{9}[@+.]?\s` + // ls -l
		`|[$%]\s)` + // shell prompts
		`|\S\s{3,}\S`) // columns

	// Text a sentence or a program quotes. It says nothing about the language
	// around it.
	quoted = regexp.MustCompile("\"[^\"]*(?:\"|$)|`[^`]*(?:`|$)|“[^”]*(?:”|$)" +
		`|<[A-Za-z][^<>]*>[^<]*</`)
	singleQuoted = regexp.MustCompile(`(^|[\s=(,:\[{])'[^']*'`)
	comment      = regexp.MustCompile(`(?:^\s*(?://|/\*|<!--)|\S\s+(?://|/\*|<!--|#))\s.*$`)
)

// StartsItem reports whether row opens a list item, message or the like.
func StartsItem(row string) bool { return listMarker.MatchString(row) }

// SentenceRTL reports whether text reads right-to-left: it starts with an RTL
// word, or is an Arabic (or Persian, Hebrew) sentence that merely opens with a
// Latin name or term, as in "CBOR parser مكتوب بالإيد". English sentences
// quoting Arabic, code and listings are not.
func SentenceRTL(text string) bool {
	for {
		marker := listMarker.FindString(text)
		if marker == "" {
			break
		}
		text = text[len(marker):]
	}
	text = strings.TrimSpace(text)
	for _, r := range text {
		if d := strong(r); d != 0 {
			if d != 'L' {
				return true
			}
			break
		}
	}
	if listing.MatchString(text) {
		return false
	}
	text = quoted.ReplaceAllString(text, " ")
	text = singleQuoted.ReplaceAllString(text, "$1 ")
	text = comment.ReplaceAllString(dropArguments(text), "")

	rtl, joining, latin, english := 0, 0, 0, 0
	for _, word := range strings.Fields(text) {
		word = strings.TrimFunc(word, func(r rune) bool {
			return r != 'ـ' && !unicode.IsLetter(r) && !unicode.IsMark(r) && !strings.ContainsRune(`/\_`, r)
		})
		switch wordScript(word) {
		case 'R':
			rtl++
			if joiningWords[word] || strings.HasSuffix(word, "ـ") {
				joining++
			}
		case 'L':
			latin++
			if englishWords[word] {
				english++
			}
		}
	}
	// One RTL word can be a name; a joining word is grammar.
	if rtl < 2 && joining == 0 {
		return false
	}
	return english == 0 || rtl > latin
}

// wordScript returns 'R' for a word in an RTL script, 'L' for a plain Latin word
// and 0 for the rest: identifiers, paths and mixtures.
func wordScript(word string) byte {
	script := byte(0)
	for i, r := range word {
		s := byte('L')
		switch {
		case IsRTL(r):
			s = 'R'
		case unicode.IsMark(r) || r == '\u200c' || r == '\u200d': // vowels, joiners
			continue
		case r >= 'a' && r <= 'z' || i == 0 && r >= 'A' && r <= 'Z':
		default:
			return 0
		}
		if script != 0 && script != s {
			return 0
		}
		script = s
	}
	return script
}

// dropArguments removes the arguments of calls, as in Bash(echo مرحبا). A
// parenthesis after a space belongs to the sentence. A call cut off by the end
// of the text is still a call.
func dropArguments(text string) string {
	var sb strings.Builder
	depth, prev := 0, ' '
	for _, r := range text {
		switch {
		case depth > 0 && r == '(':
			depth++
		case depth > 0 && r == ')':
			depth--
		case depth == 0 && r == '(' && (prev == '_' || prev < 0x80 && (unicode.IsLetter(prev) || unicode.IsDigit(prev))):
			depth = 1
			sb.WriteByte(' ')
		case depth == 0:
			sb.WriteRune(r)
		}
		prev = r
	}
	return sb.String()
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var (
	joiningWords = words(`و في من على إلى الى الي عن مع أو او أم ثم بس لو إن ان أن لأن مش لا ولا ما
		بدل جنب زي عشان علشان هو هي ده دي اللي بين بعد قبل لكن هل يا
		در از به با که را یا برای است
		של על את עם או לא זה`)
	englishWords = words(`the The a an is are was were be to of in on at for and or with this This that
		it It you You your not if If from by as can will`)
)
