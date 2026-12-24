// Package copytext restores logical-order text from terminal rows previously
// rendered by shape. It is deliberately row based: a multi-line clipboard
// selection is restored line by line and never used to infer an order between
// source paragraphs.
package copytext

import (
	"sort"
	"strings"
	"sync"

	"github.com/Har2yQn78/rtlwrap/internal/shape"
)

const (
	maxRows     = 2048
	maxRowRunes = 8192
	filler      = '\ufeff'
)

// Store retains a recent history of invertible rendered rows. Its zero value is
// usable but retains no rows; construct it with New.
type Store struct {
	mu    sync.RWMutex
	limit int
	seq   uint64
	rows  map[string]*row
}

type row struct {
	logical         []rune
	visual          []rune // as painted: no ligature fillers
	visualToLogical []int  // -1 for a blank added by the renderer
	absorbed        []bool // logical runes painted as part of the next one
	seen            uint64
}

// New returns a Store retaining at most limit recent distinct rows. Very large
// limits are capped so a hostile or unusually long terminal stream cannot turn
// clipboard restoration into unbounded memory retention.
func New(limit int) *Store {
	limit = min(max(limit, 0), maxRows)
	return &Store{limit: limit, rows: make(map[string]*row, limit)}
}

// Add records one logical/rendered row when every character painted can be
// traced to its source. visual may hold the renderer's FEFF ligature fillers,
// which are not painted, and blanks it added, mapped to -1.
func (s *Store) Add(logical []rune, visual []rune, visualToLogical []int) {
	if s == nil || s.limit == 0 || len(logical) == 0 || len(logical) > maxRowRunes {
		return
	}
	key := string(logical) + "\x00" + string(visual)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	// The renderer calls Add for every row on every frame, so the usual
	// duplicate path avoids map validation and copies.
	if r := s.rows[key]; r != nil {
		r.seen = s.seq
		return
	}
	r, ok := newRow(logical, visual, visualToLogical)
	if !ok {
		return
	}
	r.seen = s.seq
	if len(s.rows) >= s.limit {
		oldest := ""
		var seen uint64
		for k, r := range s.rows {
			if seen == 0 || r.seen < seen {
				oldest, seen = k, r.seen
			}
		}
		delete(s.rows, oldest)
	}
	s.rows[key] = r
}

// recent returns the retained rows, newest first.
func (s *Store) recent() []row {
	s.mu.RLock()
	rows := make([]row, 0, len(s.rows))
	for _, r := range s.rows {
		rows = append(rows, *r)
	}
	s.mu.RUnlock()
	sort.Slice(rows, func(i, j int) bool { return rows[i].seen > rows[j].seen })
	return rows
}

// RestoreShaped restores a selection Restore refused, provided it holds Arabic
// presentation forms: those prove it is rendered text, so leaving it alone would
// certainly paste backwards. Lines still in the store are restored from it, any
// other rendered line is recomputed, and the rest are kept. matched reports
// whether the store recognized a line, i.e. whether this session drew the text.
func (s *Store) RestoreShaped(text string) (restored string, matched, changed bool) {
	if s == nil || strings.IndexFunc(text, shape.IsShaped) < 0 {
		return text, false, false
	}
	restored, matched, _ = s.restoreShaped(text)
	return restored, matched, restored != text
}

func (s *Store) restoreShaped(text string) (restored string, matched, exact bool) {
	rows := s.recent()
	exact = true
	var out strings.Builder
	for rest := text; ; {
		line, ending, tail := splitLine(rest)
		if strings.IndexFunc(line, shape.IsRTL) < 0 {
			if same, ok := restorePaddedLine(line, rows); ok {
				line = same
			}
		} else if logical, ok := selected(line, rows); ok {
			line, matched = logical, true
		} else if strings.IndexFunc(line, shape.IsShaped) >= 0 {
			exact = false
			line = trimMargin(line, shape.Unshape(line))
		}
		out.WriteString(line)
		out.WriteString(ending)
		if tail == "" {
			break
		}
		rest = tail
	}
	return out.String(), matched, exact
}

// selected returns the source characters of the newest row showing line. The
// characters of a selection crossing a direction change are not adjacent in the
// source; they are still returned in reading order.
func selected(line string, rows []row) (string, bool) {
	core := trimExternalSpaces(line)
	for _, candidate := range []string{line, core} {
		needle := []rune(candidate)
		for _, r := range rows {
			best := ""
			for start := 0; start+len(needle) <= len(r.visual); start++ {
				if !sameRunes(r.visual[start:start+len(needle)], needle) {
					continue
				}
				text, adjacent := r.source(start, len(needle))
				if adjacent {
					return text, true
				}
				if best == "" {
					best = text
				}
			}
			if best != "" {
				return best, true
			}
		}
		if core == line {
			break
		}
	}
	return "", false
}

// trimMargin drops the margin of a right-aligned row, which is not text.
func trimMargin(line, logical string) string {
	if strings.HasPrefix(line, " ") && !strings.HasPrefix(logical, " ") {
		return strings.TrimRight(logical, " ")
	}
	return logical
}

// Restore restores each nonblank clipboard line only when every exact visual
// substring match has the same contiguous logical source interval. It preserves
// the original line endings, blank lines, trailing newline, and selected
// padding, except the margin of a right-aligned Arabic row, which is not text.
// If a selection is already known to occur in logical text, it is
// treated as ambiguous rather than risking corruption from a visual collision.
func (s *Store) Restore(text string) (string, bool) {
	if s == nil || text == "" {
		return text, false
	}
	if strings.IndexFunc(text, shape.IsShaped) >= 0 {
		restored, _, exact := s.restoreShaped(text)
		if !exact || restored == text {
			return text, false
		}
		return restored, true
	}
	rows := s.recent()
	if len(rows) == 0 {
		return text, false
	}

	var out strings.Builder
	out.Grow(len(text))
	for rest := text; ; {
		line, ending, tail := splitLine(rest)
		if !blank(line) {
			restored, ok := restorePaddedLine(line, rows)
			if !ok {
				return text, false
			}
			// An unchanged LTR/number line is safe inside a mixed multiline
			// selection. A changed candidate that is also known logical text is
			// a collision, so leave the whole clipboard untouched.
			if restored != line && (knownLogical(line, rows) || knownLogical(trimExternalSpaces(line), rows)) {
				return text, false
			}
			out.WriteString(restored)
		} else {
			out.WriteString(line)
		}
		out.WriteString(ending)
		if tail == "" {
			break
		}
		rest = tail
	}
	result := out.String()
	if result == text {
		return text, false
	}
	return result, true
}

func newRow(logical, visual []rune, m []int) (*row, bool) {
	if len(visual) != len(m) {
		return nil, false
	}
	r := &row{logical: append([]rune(nil), logical...), absorbed: make([]bool, len(logical))}
	seen := make([]bool, len(logical))
	fillers := 0
	for i, li := range m {
		if visual[i] == filler {
			fillers++
			continue
		}
		if li == -1 && visual[i] == ' ' {
			r.visual = append(r.visual, ' ')
			r.visualToLogical = append(r.visualToLogical, -1)
			continue
		}
		if li < 0 || li >= len(logical) || seen[li] {
			return nil, false
		}
		seen[li] = true
		r.visual = append(r.visual, visual[i])
		r.visualToLogical = append(r.visualToLogical, li)
		// The lam is the nearest letter before the alef; marks can follow it.
		if shape.IsLamAlef(visual[i]) && !shape.IsLamAlef(logical[li]) {
			lam := li - 1
			for lam >= 0 && logical[lam] != 'ل' {
				lam--
			}
			if lam < 0 {
				return nil, false
			}
			r.absorbed[lam] = true
		}
	}
	for li, ok := range seen {
		if ok == r.absorbed[li] { // unaccounted for, or painted twice
			return nil, false
		}
		if r.absorbed[li] {
			fillers--
		}
	}
	return r, fillers == 0
}

// source returns the source text of a run of painted cells, in source order,
// and whether it was contiguous there.
func (r row) source(start, length int) (string, bool) {
	var indices []int
	for x := start; x < start+length; x++ {
		li := r.visualToLogical[x]
		if li < 0 {
			continue
		}
		indices = append(indices, li)
		if shape.IsLamAlef(r.visual[x]) {
			for lam := li - 1; lam >= 0; lam-- {
				if r.absorbed[lam] {
					indices = append(indices, lam)
					break
				}
			}
		}
	}
	if len(indices) == 0 {
		return "", false
	}
	sort.Ints(indices)
	adjacent := true
	text := make([]rune, len(indices))
	for i, li := range indices {
		text[i] = r.logical[li]
		adjacent = adjacent && li == indices[0]+i
	}
	return string(text), adjacent
}

func sameRunes(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func splitLine(text string) (line, ending, tail string) {
	i := strings.IndexByte(text, '\n')
	if i < 0 {
		return text, "", ""
	}
	line, ending = text[:i], "\n"
	if strings.HasSuffix(line, "\r") {
		line = line[:len(line)-1]
		ending = "\r\n"
	}
	return line, ending, text[i+1:]
}

func blank(line string) bool { return strings.TrimSpace(line) == "" }

func knownLogical(selected string, rows []row) bool {
	needle := []rune(selected)
	for _, r := range rows {
		if containsRunes(r.logical, needle) {
			return true
		}
	}
	return false
}

// restoreLine distinguishes no rendered occurrence from an unsafe occurrence;
// callers must not turn the latter into a padded fallback match.
func restoreLine(selected []rune, rows []row) (string, bool, bool) {
	var candidate string
	found := false
	for _, r := range rows {
		for start := 0; start+len(selected) <= len(r.visual); start++ {
			if !sameRunes(r.visual[start:start+len(selected)], selected) {
				continue
			}
			logical, ok := r.source(start, len(selected))
			if !ok {
				// The bytes do match a rendered row, but this particular selection
				// cannot describe one logical interval. Do not let another row make
				// that unsafe occurrence appear valid.
				return "", true, false
			}
			if !found {
				candidate, found = logical, true
			} else if candidate != logical {
				return "", true, false
			}
		}
	}
	return candidate, found, found
}

// restorePaddedLine first prefers an exact rendered substring. A terminal
// selection may include grid padding outside the row's used cells, though, so
// if exact matching fails it restores a core with only external ASCII spaces
// removed and puts those spaces back verbatim.
func restorePaddedLine(line string, rows []row) (string, bool) {
	exact, exactFound, exactOK := restoreLine([]rune(line), rows)
	if exactFound && !exactOK {
		return "", false
	}
	core := trimExternalSpaces(line)
	if core == line {
		return exact, exactFound && exactOK
	}
	if core == "" {
		return "", false
	}
	paddingStart := len(line) - len(strings.TrimLeft(line, " "))
	paddingEnd := len(line) - len(strings.TrimRight(line, " "))
	inner, innerFound, innerOK := restoreLine([]rune(core), rows)
	if innerFound && !innerOK {
		return "", false
	}
	if innerFound {
		padded := line[:paddingStart] + inner + line[len(line)-paddingEnd:]
		if exactFound && exact != padded {
			return "", false
		}
		return padded, true
	}
	return exact, exactFound && exactOK
}

func trimExternalSpaces(line string) string {
	start, end := 0, len(line)
	for start < end && line[start] == ' ' {
		start++
	}
	for end > start && line[end-1] == ' ' {
		end--
	}
	return line[start:end]
}

func containsRunes(haystack, needle []rune) bool {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return false
	}
	for start := 0; start+len(needle) <= len(haystack); start++ {
		if sameRunes(haystack[start:start+len(needle)], needle) {
			return true
		}
	}
	return false
}
