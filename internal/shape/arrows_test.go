package shape

import (
	"strings"
	"testing"
)

// The steps of a path written with "←" in an Arabic sentence follow each other
// from right to left, each one displayed as written.
func TestLeftArrowsOrderStepsRightToLeft(t *testing.T) {
	for in, want := range map[string]string{
		"4. ارجع لـ Visual Studio ← View ← Team Explorer ← Pending Changes، وابعتلي صورة.": "Pending Changes ← Team Explorer ← View ← Visual Studio",
		"كليك يمين على Acme.Web ← Add Items to Folder، وابعتلي صورة":                       "Add Items to Folder ← Acme.Web",
		"من Visual Studio: Tools ← Command Line ← Developer PowerShell، والصق":             "Developer PowerShell ← Command Line ← Visual Studio: Tools",
		"Settings ← General ← About وبعدين اقفل الشاشة":                                    "About ← General ← Settings",
		"افتح Changes ← Detected: 23 add(s) ← Promote":                                     "Promote ← Detected: 23 add(s) ← Changes",
		"افتح Changes ← 23 files ← Promote":                                                "Promote ← 23 files ← Changes",
		"افتح Changes ← 2 of 5 files ← Promote":                                            "Promote ← 2 of 5 files ← Changes",
		"افتح File ← Save As... ← OK":                                                      "OK ← Save As... ← File",
		"افتح File ← Save (optional) ← OK":                                                 "OK ← Save (optional) ← File",
		"افتح File ← \"Save As\" ← OK":                                                     "OK ← \"Save As\" ← File",
		"افتح /usr/bin ← --flag ← foo() تمام":                                              "foo() ← --flag ← /usr/bin",
		"افتح Zoom ← 100% ← 20-30 ← OK":                                                    "OK ← 20-30 ← 100% ← Zoom",
		"افتح A ⇐ B ⬅ C":                                                                   "C ⬅ B ⇐ A",
		"פתח את Settings ← General ← About":                                                "About ← General ← Settings",
	} {
		got := ShapeIn(in, Sentence)
		if !strings.Contains(got, want) {
			t.Errorf("%q displayed as\n     %q\nwant %q in it", in, got, want)
		}
		if strings.Contains(in, "23 files") || strings.Contains(in, "2 of 5") {
			continue // the fallback cannot tell which side the number belongs to
		}
		if back := strings.TrimSpace(Unshape(strings.Repeat(" ", 20) + got)); back != in {
			t.Errorf("Unshape(%q) =\n     %q\nwant %q", got, back, in)
		}
	}
}

// A row of an Arabic paragraph can hold nothing but the middle of a path.
func TestLeftArrowsOnWrappedRow(t *testing.T) {
	const row, want = "Tools ← Command Line ← PowerShell", "PowerShell ← Command Line ← Tools"
	if got, _, _, _ := LayoutUnmirrored([]rune(row), RTL); string(got) != want {
		t.Errorf("in an RTL paragraph: %q, want %q", string(got), want)
	}
}

// Everything that is not an Arabic sentence is displayed exactly as sent.
func TestArrowsLeaveEnglishAlone(t *testing.T) {
	for _, line := range []string{
		"Settings ← General ← About",
		"File → Save As... → OK",
		"  ▸▸ bypass permissions on (shift+tab to cycle) · ← 1 agent",
		"x ← 5",
		"← back",
		"main ← feature (3 commits)",
		"Use ← and → to move, ↑/↓ to select",
		"A ← B → C ↔ D",
		"  4. View ← Team Explorer ← 23 files",
		"x <- y; ptr->field; a => b",
		"│ Settings ← General │ A ← B │",
		"$ git log main..dev ← 20-30",
	} {
		for _, d := range []Direction{FirstWord, Sentence, AllRTL} {
			if got := ShapeIn(line, d); got != line {
				t.Errorf("policy %d: %q displayed as %q", d, line, got)
			}
		}
	}
	// English sentences and code that quote Arabic keep their path too.
	for _, line := range []string{
		"Open Settings ← General and look for the word سلام",
		`echo Settings ← General "مرحبا بك في التطبيق"`,
	} {
		if got := ShapeIn(line, Sentence); !strings.Contains(got, "Settings ← General") {
			t.Errorf("%q displayed as %q", line, got)
		}
	}
}

// In Arabic too, only a spaced "←" joins steps.
func TestOtherArrowsInArabicUnchanged(t *testing.T) {
	for in, want := range map[string]string{
		"افتح Settings → General → About الأول": "Settings → General → About",
		"الأمر x<-y و ptr->field تمام":          "x<-y",
		"الكود a←b هنا":                         "a←b",
		"استخدم Left ← Right → للتنقل":          "Left ← Right",
		// an English sentence about an Arabic label
		"تم تعديل المهنة — the label is bound to vm.isUpdated ← IsUpdated, which is a boolean on the card": "vm.isUpdated ← IsUpdated",
	} {
		if got := ShapeIn(in, Sentence); !strings.Contains(got, want) {
			t.Errorf("%q displayed as %q, want %q in it", in, got, want)
		}
	}
}
