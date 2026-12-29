package shape

import (
	"strings"
	"testing"
)

// Each token must be displayed as written inside Arabic text.
func TestTokensStayWhole(t *testing.T) {
	for _, token := range []string{
		"20", "20-30", "2026-12-24", "٢٠٢٦-١٢-٢٤", "10:30-11:45", "100%", "٢٠%", "20%-30%", "+20", "-5", "$20", "20$",
		"#20", "~20", "1920×1080", "1,000.50", "2+3=5", "2 + 3 = 5", "5 - 3 = 2", ">= 20", "(20)", "(-5)", "[5/7]", "(25%)",
		"+20 100-123-4567", "+20 10 1234 5678", "foo()", "(foo)", "--flag", "-v", "/Users/a/b", "~/.zshrc", ".env", "C++", "C#",
		"$HOME", "</b>", "v2.1.358", "20ms", "-20px", "file.go:20", "Home → Settings",
	} {
		for _, line := range []string{"كلمة " + token + " هنا", token + " كلمة", "كلمة " + token, "run كلمة " + token + " now"} {
			if strings.HasPrefix(line, token) && strings.Contains(token, "→") {
				continue // starts an LTR paragraph
			}
			visual := Shape(line)
			if !strings.Contains(visual, token) {
				t.Errorf("%q displayed as %q", line, visual)
			}
			// A right-aligned row is recognized by its margin.
			margin := strings.Repeat(" ", 20)
			if got := strings.TrimSpace(Unshape(margin + visual)); strings.HasPrefix(line, "كلمة") && !strings.Contains(token, "→") && got != line {
				t.Errorf("Unshape(%q) = %q, want %q", visual, got, line)
			}
		}
	}
}

func TestSeparateNumbersFollowTheText(t *testing.T) {
	for in, want := range map[string]string{
		"من 5 - 7 أيام":   "7 - 5",
		"أرقام 1, 2, 3":   "3 ,2 ,1",
		"الناتج = 20":     "20 = ",
		"يعني foo().":     ".foo()",
		"خطوة 1 → خطوة 2": " ← 1",
		"الأول ← الثاني":  " ← ",
		"اضغط ← أو →":     "→ ",
		"A → B في":        "A → B",
	} {
		if got := Shape(in); !strings.Contains(got, want) {
			t.Errorf("%q displayed as %q, want %q in it", in, got, want)
		}
	}
}

func TestAttachedArabicPrefix(t *testing.T) {
	for in, want := range map[string]string{
		"في foo() و/Users/me و--flag بقوا": "--flagﻭ /Users/meﻭ foo()",
		"الزيادة و+20 هنا":                 "+20ﻭ",
		"استخدم بـ--flag هنا":              "--flag",
		"و20-30 يوم":                       "20-30ﻭ",
		"فروع (├──) هنا":                   "(├──)",
		"افتح ملف.txt هنا":                 "txt.ﻒﻠﻣ",
	} {
		if got := Shape(in); !strings.Contains(got, want) {
			t.Errorf("%q displayed as %q, want %q in it", in, got, want)
		}
	}
}

// A quotation holding Arabic opens on its right, whatever its first word is. One
// holding only Latin text or code stays as written.
func TestQuotesAroundMixedText(t *testing.T) {
	for in, want := range map[string]string{
		`بمعنى "x قيمتها 5"، هنا`:         `"5 ﺎﻬﺘﻤﻴﻗ x" ﻰﻨﻌﻤﺑ`,
		`قول "امسح foo" دلوقتي`:           `"foo ﺢﺴﻣﺍ" ﻝﻮﻗ`,
		`افتح "Save As" هنا`:              `"Save As"`,
		`شغل --name="my file" هنا`:        `--name="my file"`,
		`شغل git commit -m "a b" و تمام`:  `git commit -m "a b"`,
		`الملف "foo.go" و "bar baz" تمام`: `"bar baz" ﻭ "foo.go"`,
	} {
		got := ShapeIn(in, Sentence)
		if !strings.Contains(got, want) {
			t.Errorf("%q displayed as %q, want %q in it", in, got, want)
		}
		if back := strings.TrimSpace(Unshape(strings.Repeat(" ", 20) + got)); back != in {
			t.Errorf("Unshape(%q) = %q, want %q", got, back, in)
		}
	}
	const english = `He said "x is 5" and "مرحبا x" there`
	if got := ShapeIn(english, Sentence); !strings.HasPrefix(got, `He said "x is 5" and "`) || !strings.HasSuffix(got, `" there`) {
		t.Errorf("%q displayed as %q", english, got)
	}
}

// An arrow with nothing after it is the sign itself, not a step forward.
func TestLoneArrowKeepsItsShape(t *testing.T) {
	for in, want := range map[string]string{
		"أسهم تانية زي →.":    "→",
		"السهم (→) هنا":       "→",
		"السهم →، وبعدين":     "→",
		"خطوة أولى → خطوة":    "←",
		"خطوة أولى → (خطوة)":  "←",
		"السطر اللي بيكمل → ": "←",
	} {
		if got := ShapeIn(in, Sentence); !strings.Contains(got, want) {
			t.Errorf("%q displayed as %q, want %q in it", in, got, want)
		}
	}
}
