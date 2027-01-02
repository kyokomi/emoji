package main

import (
	"io"
	"maps"
	"strings"
	"testing"
)

func TestGenerateUnicodeorgCodeMapNormalizesWhitespace(t *testing.T) {
	const chart = `<table>
		<tr><td>1</td><td>U+1F469 U+200D U+1F4BB</td><td></td><td>woman technologist</td><td></td></tr>
		<tr><td>2</td><td>U+1F469 U+200D U+1F4BB</td><td></td><td>woman&nbsp;technologist</td><td></td></tr>
		<tr><td>3</td><td>U+1F44D</td><td></td><td>thumbs
			up</td><td></td></tr>
	</table>`
	got, err := generateUnicodeorgCodeMap(io.NopCloser(strings.NewReader(chart)))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"woman_technologist": `"\U0001f469\u200d\U0001f4bb"`,
		"thumbs_up":          `"\U0001f44d"`,
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGenerateUnicodeorgCodeMapSkipsInvalidRows(t *testing.T) {
	const chart = `<table>
		<tr><td>1</td><td>U+1F3F3 U+FE0F U+200D U+1F308</td><td></td><td>⊛ rainbow flag</td><td></td></tr>
		<tr><td>2</td><td> </td><td></td><td>rainbow flag</td><td></td></tr>
		<tr><td>3</td><td>U+1F600</td><td></td><td>⊛ </td><td></td></tr>
		<tr><td>4</td><td>U+1F600 U+D800</td><td></td><td>broken</td><td></td></tr>
		<tr><td>5</td><td>U+110000</td><td></td><td>out of range</td><td></td></tr>
	</table>`
	got, err := generateUnicodeorgCodeMap(io.NopCloser(strings.NewReader(chart)))
	if err != nil {
		t.Fatal(err)
	}
	const want = `"\U0001f3f3\ufe0f\u200d\U0001f308"`
	if len(got) != 1 || got["rainbow_flag"] != want {
		t.Errorf("got %v, want only rainbow_flag mapped to %s", got, want)
	}
}

func TestGenerateUnicodeorgCodeMapRequiresValidRows(t *testing.T) {
	for _, chart := range []string{
		`<html></html>`,
		`<table><tr><td>1</td><td></td><td></td><td>rainbow flag</td><td></td></tr></table>`,
	} {
		if _, err := generateUnicodeorgCodeMap(io.NopCloser(strings.NewReader(chart))); err == nil {
			t.Errorf("expected an error for chart with no usable rows: %s", chart)
		}
	}
}

func TestUnifiedToChar(t *testing.T) {
	got, err := UnifiedToChar("1F3F3-FE0F-200D-1F308")
	if err != nil || got != "\U0001F3F3\uFE0F\u200D\U0001F308" {
		t.Errorf("got (%q, %v), want rainbow flag and no error", got, err)
	}
	for _, input := range []string{"D800", "110000", "1F600-DFFF", "1F600-"} {
		if got, err := UnifiedToChar(input); err == nil || got != "" {
			t.Errorf("UnifiedToChar(%q) = (%q, %v), want empty string and error", input, got, err)
		}
	}
}
