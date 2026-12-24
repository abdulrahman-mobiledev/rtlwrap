package shape

import "github.com/benoitkugler/textprocessing/fribidi"

// TableSeparators returns the indices of the column separators when row is a
// table (or boxed) row holding RTL text, and nil otherwise.
func TableSeparators(row []rune) []int {
	var box, pipes []int
	rtl := false
	first, last := -1, -1
	for i, r := range row {
		switch r {
		case '│', '┃', '║', '┆', '┇', '┊', '┋':
			box = append(box, i)
		case '|':
			pipes = append(pipes, i)
		}
		if r != ' ' {
			if first < 0 {
				first = i
			}
			last = i
		}
		rtl = rtl || IsRTL(r)
	}
	if !rtl {
		return nil
	}
	if len(box) >= 2 {
		return box
	}
	// An ASCII pipe is ordinary punctuation unless the row is framed by them.
	if len(pipes) >= 2 && pipes[0] == first && pipes[len(pipes)-1] == last {
		return pipes
	}
	return nil
}

// IsRTL reports whether r is a strong right-to-left character.
func IsRTL(r rune) bool {
	if r < 0x590 {
		return false
	}
	t := fribidi.GetBidiType(r)
	return t == fribidi.RTL || t == fribidi.AL
}

// IsLamAlef reports whether r is a mandatory lam-alef ligature.
func IsLamAlef(r rune) bool { return r >= 0xfef5 && r <= 0xfefc }

// TreePrefix returns the length of the tree branches drawn before an RTL name,
// as in "│   ├── ", or 0.
func TreePrefix(row []rune) int {
	branch := false
	for i, r := range row {
		switch r {
		case '├', '└', '╰', '│':
			branch = true
		case ' ', '─', '\u00a0':
		default:
			if !branch {
				return 0
			}
			for _, r := range row[i:] {
				if IsRTL(r) {
					return i
				}
			}
			return 0
		}
	}
	return 0
}
