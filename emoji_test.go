package emoji

import (
	"bytes"
	"math"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

const (
	beerKey  = ":beer:"
	beerText = " ビール!!!"
	flag     = ":flag-us:"
	plusOne  = ":+1:"
)

var testFText = "test " + Emojize(beerKey) + beerText
var testText = Emojize(beerKey) + beerText

func TestFlag(t *testing.T) {
	f := Emojize(flag)
	expected := "\U0001f1fA\U0001f1f8"
	if f != expected {
		t.Error("emojize ", f, "!=", expected)
	}
	for _, input := range []string{
		"foo:flag-us:bar",
		":flag-us:bar",
		"foo:flag-us:",
		":flag-usa:",
		":flag-US:",
	} {
		if got := Emojize(input); got != input {
			t.Errorf("Emojize(%q) = %q, want %q", input, got, input)
		}
	}
	if got, want := Sprint("foo:flag-us:bar"), "foo"+expected+"bar"; got != want {
		t.Errorf("Sprint(%q) = %q, want %q", "foo:flag-us:bar", got, want)
	}
}

func TestPlusOne(t *testing.T) {
	f := Emojize(plusOne)
	expected := "\U0001f44d "
	if f != expected {
		t.Error("emojize ", f, "!=", expected)
	}
}

func TestCircledM(t *testing.T) {
	if got, want := Emojize(":m:"), "\u24c2\ufe0f"+ReplacePadding; got != want {
		t.Errorf("Emojize(%q) = %q, want %q", ":m:", got, want)
	}
	if got, want := Emojize(":circled_M:"), "\u24c2"+ReplacePadding; got != want {
		t.Errorf("Emojize(%q) = %q, want %q", ":circled_M:", got, want)
	}
}

func TestMultiColons(t *testing.T) {
	var buf bytes.Buffer
	_, err := Fprint(&buf, "A :smile: and another: :smile:")
	if err != nil {
		t.Error("Fprint ", err)
	}

	testCase := "A " + Emojize(":smile:") + " and another: " + Emojize(":smile:")
	if buf.String() != testCase {
		t.Error("Fprint ", buf.String(), "!=", testCase)
	}
}

func TestContinuityColons(t *testing.T) {
	var buf bytes.Buffer
	_, err := Fprint(&buf, "::smile:")
	if err != nil {
		t.Error("Fprint ", err)
	}

	testCase := ":" + Emojize(":smile:")
	if buf.String() != testCase {
		t.Error("Fprint ", buf.String(), "!=", testCase)
	}
}

func TestShortCodeAfterColon(t *testing.T) {
	smile := Emojize(":smile:")
	for _, tt := range []struct{ input, want string }{
		{"12:30:smile:", "12:30" + smile},
		{"提醒:午餐:smile::beer:！", "提醒:午餐" + smile + Emojize(beerKey) + "！"},
		{":abc:smile:", Emojize(":abc:") + "smile:"},
		{"12:30:unknown:", "12:30:unknown:"},
	} {
		if got := Sprint(tt.input); got != tt.want {
			t.Errorf("Sprint(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCodeMap(t *testing.T) {
	codes := CodeMap()
	if len(codes) == 0 {
		t.Fatal("empty emoji code map")
	}
	for code, value := range codes {
		if value == "" || !utf8.ValidString(value) || strings.ContainsRune(value, '\uFFFD') {
			t.Errorf("invalid emoji %q for %q", value, code)
		}
		if got, want := Sprint(code), value+ReplacePadding; got != want {
			t.Errorf("Sprint(%q) = %q, want %q", code, got, want)
		}
	}
}

func TestRevCodeMap(t *testing.T) {
	codes := CodeMap()
	seen := make(map[string]bool, len(codes))
	for value, aliases := range RevCodeMap() {
		if len(aliases) == 0 {
			t.Errorf("no aliases for %q", value)
		}
		for _, alias := range aliases {
			if seen[alias] {
				t.Errorf("duplicate alias %q", alias)
			}
			seen[alias] = true
			if got, ok := codes[alias]; !ok || got != value {
				t.Errorf("CodeMap()[%q] = %q, want %q", alias, got, value)
			}
		}
	}
	for code := range codes {
		if !seen[code] {
			t.Errorf("missing alias %q in reverse map", code)
		}
	}
}

func TestHasAlias(t *testing.T) {
	hasAlias := HasAlias(":+1:")
	if !hasAlias {
		t.Error(":+1: doesn't have an alias")
	}
	hasAlias = HasAlias(":no-good:")
	if hasAlias {
		t.Error(":no-good: has an alias")
	}
}

func TestNormalizeShortCode(t *testing.T) {
	test := ":thumbs_up:"
	expected := ":+1:"
	normalized := NormalizeShortCode(test)
	if normalized != expected {
		t.Errorf("Normalized %q != %q", test, expected)
	}
	test = ":no-good:"
	normalized = NormalizeShortCode(test)
	if normalized != test {
		t.Errorf("Normalized %q != %q", test, normalized)
	}
}

func TestPrint(t *testing.T) {
	_, err := Print(beerKey, beerText)
	if err != nil {
		t.Error("Print ", err)
	}
}

func TestPrintln(t *testing.T) {
	_, err := Println(beerKey, beerText)
	if err != nil {
		t.Error("Println ", err)
	}
}

func TestPrintf(t *testing.T) {
	_, err := Printf("%s "+beerKey+beerText, "test")
	if err != nil {
		t.Error("Printf ", err)
	}
}

func TestFprint(t *testing.T) {
	var buf bytes.Buffer
	_, err := Fprint(&buf, beerKey+beerText)
	if err != nil {
		t.Error("Fprint ", err)
	}

	if buf.String() != testText {
		t.Error("Fprint ", buf.String(), testText)
	}
}

func TestFprintln(t *testing.T) {
	var buf bytes.Buffer
	_, err := Fprintln(&buf, beerKey+beerText)
	if err != nil {
		t.Error("Fprintln ", err)
	}

	if buf.String() != (testText + "\n") {
		t.Error("Fprintln ", buf.String(), (testText + "\n"))
	}
}

func TestFprintf(t *testing.T) {
	var buf bytes.Buffer
	_, err := Fprintf(&buf, "%s "+beerKey+beerText, "test")
	if err != nil {
		t.Error("Fprintf ", err)
	}

	if buf.String() != testFText {
		t.Error("Fprintf ", buf.String(), testFText)
	}
}

func TestSprint(t *testing.T) {
	convertBeer := Sprint(beerKey, beerText)
	if convertBeer != testText {
		t.Error("Sprint ", convertBeer, testText)
	}
}

func TestSprintf(t *testing.T) {
	convertBeer := Sprintf("%s "+beerKey+beerText, "test")
	if convertBeer != testFText {
		t.Error("Sprintf ", convertBeer, testFText)
	}
}

func TestSprintfShortCodeAfterTime(t *testing.T) {
	got := Sprintf("午餐 %02d:%02d%s！", 12, 30, ":smile:")
	want := "午餐 12:30" + Emojize(":smile:") + "！"
	if got != want {
		t.Errorf("Sprintf() = %q, want %q", got, want)
	}
}

func TestErrorf(t *testing.T) {
	err := Errorf("%s "+beerKey+beerText, "test")
	if err.Error() != testFText {
		t.Error("Errorf ", err, testFText)
	}
}

func TestSprintMulti(t *testing.T) {
	convertBeer := Sprint(beerKey, beerText, beerKey, beerText)
	if convertBeer != (testText + testText) {
		t.Error("Sprint ", convertBeer, testText)
	}
}

func TestConcurrentAccess(t *testing.T) {
	const (
		goroutines = 16
		iterations = 100
	)
	wantSprint := "12:30" + Emojize(":smile:") + " \U0001f1fA\U0001f1f8"
	wantBeer := Emojize(beerKey)

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				if got := Sprint("12:30:smile: :flag-us:"); got != wantSprint {
					t.Errorf("Sprint() = %q, want %q", got, wantSprint)
				}
				if got := Emojize(beerKey); got != wantBeer {
					t.Errorf("Emojize(%q) = %q, want %q", beerKey, got, wantBeer)
				}
				if len(CodeMap()) == 0 {
					t.Error("CodeMap() returned empty map")
				}
				if len(RevCodeMap()) == 0 {
					t.Error("RevCodeMap() returned empty map")
				}
				if !HasAlias(":+1:") {
					t.Error("HasAlias(:+1:) = false, want true")
				}
				if got := NormalizeShortCode(":thumbs_up:"); got != ":+1:" {
					t.Errorf("NormalizeShortCode(:thumbs_up:) = %q, want %q", got, ":+1:")
				}
			}
		}()
	}
	wg.Wait()
}

// Copyright 2016 The Hugo Authors. All rights reserved.
// source: https://github.com/spf13/hugo/blob/master/helpers/emoji_test.go

func BenchmarkFprint(b *testing.B) {
	f := func(in []byte) []byte {
		buff := getBuffer()
		defer putBuffer(buff)
		if _, err := Fprint(buff, string(in)); err != nil {
			return nil
		}

		bc := make([]byte, buff.Len())
		copy(bc, buff.Bytes())
		return bc
	}

	doBenchmarkEmoji(b, f)
}

func BenchmarkSprint(b *testing.B) {
	f := func(in []byte) []byte {
		return []byte(Sprint(string(in)))
	}

	doBenchmarkEmoji(b, f)
}

func doBenchmarkEmoji(b *testing.B, f func(in []byte) []byte) {
	type input struct {
		in     []byte
		expect []byte
	}

	data := []struct {
		input  string
		expect string
	}{
		{"A :smile: a day", Sprint("A :smile: a day")},
		{"A :smile: and a :beer: day keeps the doctor away", Sprint("A :smile: and a :beer: day keeps the doctor away")},
		{"A :smile: a day and 10 " + strings.Repeat(":beer: ", 10), Sprint("A :smile: a day and 10 " + strings.Repeat(":beer: ", 10))},
		{"No smiles today.", "No smiles today."},
		{"No smiles for you or " + strings.Repeat("you ", 1000), "No smiles for you or " + strings.Repeat("you ", 1000)},
	}

	var in = make([]input, b.N*len(data))
	var cnt = 0
	for i := 0; i < b.N; i++ {
		for _, this := range data {
			in[cnt] = input{[]byte(this.input), []byte(this.expect)}
			cnt++
		}
	}

	b.ResetTimer()
	cnt = 0
	for i := 0; i < b.N; i++ {
		for j := range data {
			currIn := in[cnt]
			cnt++
			result := f(currIn.in)
			// The Emoji implementations gives slightly different output.
			diffLen := len(result) - len(currIn.expect)
			diffLen = int(math.Abs(float64(diffLen)))
			if diffLen > 30 {
				b.Fatalf("[%d] emoji std, got \n%q but expected \n%q", j, result, currIn.expect)
			}
		}
	}
}

var bufferPool = &sync.Pool{
	New: func() interface{} {
		return &bytes.Buffer{}
	},
}

func getBuffer() (buf *bytes.Buffer) {
	return bufferPool.Get().(*bytes.Buffer)
}

func putBuffer(buf *bytes.Buffer) {
	buf.Reset()
	bufferPool.Put(buf)
}
