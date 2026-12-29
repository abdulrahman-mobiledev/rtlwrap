package shape

import "testing"

func TestSentenceDirection(t *testing.T) {
	for _, tc := range []struct {
		text string
		rtl  bool
	}{
		// Arabic sentences that open with a Latin word.
		{"5. CBOR parser مكتوب بالإيد (DataMap.cs) بدل System.Text.Json الرسمي.", true},
		{"6. Default صامت في IsInStock (PriceParser.cs:197-218).", true},
		{"7. OrderStatus قيمته الصفرية Pending (OrderResult.cs:7)، يعني أي default بيتقري", true},
		{"- Apple مش محددة الـ encoding، والكود بيخمن شكلين.", true},
		{"- itemID في الـ Model والباقي itemId. الستاندرد Id.", true},
		{"- out parameters جنب الـ result (CA1021): ReadPrice, ReadCount, Create, IsInStock.", true},
		{"- OrderService.cs:39-79: Create(..., out string setup) بيستخدم exceptions كـ control flow", true},
		{"- Fields: الستاندرد _camelCase و s_ للـ static، والكود كله this.x = x.", true},
		{"- OrderService.cs:64: الرسالة \"a value is missing\" مابتقولش أنهي setting", true},
		{"Naming و conventions", true},
		{"❯ npm install الأول وبعدين شغله", true},
		{"الـ for loop is broken", true}, // the first word still decides on its own
		{"Option A: שלום עולם", true},

		// English sentences quoting Arabic.
		{"The word سلام means peace in Arabic.", false},
		{"The phrase السلام عليكم ورحمة الله means peace be upon you", false},
		{"run الأمر now", false},
		{"plain English", false},

		// Code, commands and listings.
		{`git commit -m "إصلاح اتجاه السطور في الجدول"`, false},
		{`⏺ Bash(git commit -m "إصلاح اتجاه السطور في`, false},
		{"⏺ Bash(echo مرحبا بك في التطبيق)", false},
		{`const title = "مرحبا بك في التطبيق";`, false},
		{`const title = 'مرحبا بك في التطبيق';`, false},
		{"<Text>أهلا وسهلا بيك في التطبيق</Text>", false},
		{"x := load() // تحميل البيانات من السيرفر", false},
		{"npm run build  # يبني المشروع كله من الأول", false},
		{"12 +  title: مرحبا بك في التطبيق", false},
		{"-rw-r--r--  1 abdo  staff  48 Dec 24 11:36 ملف جديد في المشروع", false},
		{"ec4f521 إصلاح الجداول في العربي", false},
		{"$ echo مرحبا بك في التطبيق", false},
		{"server     شغال من امبارح     ok", false},
		{"/Users/me/سطح المكتب/ملف", false},
	} {
		if got := SentenceRTL(tc.text); got != tc.rtl {
			t.Errorf("SentenceRTL(%q) = %v, want %v", tc.text, got, tc.rtl)
		}
	}
}

// A right-to-left row may now start, at the right, with a Latin word.
func TestUnshapeLatinFirstArabicRow(t *testing.T) {
	const want = "CBOR parser مكتوب بالإيد بدل الرسمي"
	if got := Unshape(ShapeIn(want, Sentence)); got != want {
		t.Errorf("Unshape = %q, want %q", got, want)
	}
}
