package main

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseGemojiCodeMap(t *testing.T) {
	const data = `[
		{"aliases": ["m", "  circled  m ", "bad:alias", ""], "emoji": "\u24C2\uFE0F"},
		{"aliases": ["smile"], "emoji": "😄"},
		{"aliases": ["replacement"], "emoji": "\uFFFD"},
		{"aliases": ["empty"], "emoji": ""}
	]`
	got, err := parseGemojiCodeMap([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"m":         `"\u24c2\ufe0f"`,
		"circled_m": `"\u24c2\ufe0f"`,
		"smile":     `"\U0001f604"`,
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// Verify empty or all-invalid payloads fail loudly.
	for _, empty := range []string{`[]`, `[{"aliases": ["bad:name"], "emoji": "😄"}]`} {
		if _, err := parseGemojiCodeMap([]byte(empty)); err == nil {
			t.Errorf("expected error for empty/invalid gemoji data: %s", empty)
		}
	}
}

func TestParseEmojoCodeMap(t *testing.T) {
	const data = `[
		{"Shortcode": ":m:", "Emoji": "\u24C2\uFE0F"},
		{"Shortcode": ":thumbs up:", "Emoji": "👍"},
		{"Shortcode": ":a:b:", "Emoji": "😀"},
		{"Shortcode": "::", "Emoji": "😀"},
		{"Shortcode": ":broken:", "Emoji": "\uFFFD"}
	]`
	got, err := parseEmojoCodeMap([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"m":         `"\u24c2\ufe0f"`,
		"thumbs_up": `"\U0001f44d"`,
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	for _, empty := range []string{`[]`, `[{"Shortcode": ":a:b:", "Emoji": "😀"}]`} {
		if _, err := parseEmojoCodeMap([]byte(empty)); err == nil {
			t.Errorf("expected error for empty/invalid emojo data: %s", empty)
		}
	}
}

func TestParseEmojiDataCodeMap(t *testing.T) {
	const data = `[
		{"unified": "24C2-FE0F", "short_name": "m"},
		{"unified": "1F600", "short_name": "obsolete_face", "obsoleted_by": "1F604"},
		{"unified": "D800", "short_name": "bad_surrogate"},
		{"unified": "1F600", "short_name": "bad:colon"},
		{"unified": "", "short_name": "empty_unified"},
		{"unified": "1F44D", "short_name": "thumbs\u00a0up"}
	]`
	got, err := parseEmojiDataCodeMap([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"m":             `"\u24c2\ufe0f"`,
		"obsolete_face": `"\U0001f604"`,
		"thumbs_up":     `"\U0001f44d"`,
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	for _, empty := range []string{`[]`, `[{"unified": "D800", "short_name": "bad"}]`} {
		if _, err := parseEmojiDataCodeMap([]byte(empty)); err == nil {
			t.Errorf("expected error for empty/invalid emoji-data: %s", empty)
		}
	}
}

func TestBuildRevCodeMapAndCreateCodeMapSource(t *testing.T) {
	codeMap := map[string]string{
		"ab":  `"\U0001f600"`,
		"Ab":  `"\U0001f600"`,
		"aa":  `"\U0001f600"`,
		"a":   `"\U0001f600"`,
		"m":   `"\u24c2\ufe0f"`,
		"M":   `"\u24c2\ufe0f"`,
		"zzz": `"\U0001f600"`,
	}
	rev := buildRevCodeMap(codeMap)
	wantSmile := []string{"a", "aa", "ab", "Ab", "zzz"}
	if !slices.Equal(rev[`"\U0001f600"`], wantSmile) {
		t.Errorf("rev smile aliases = %v, want %v", rev[`"\U0001f600"`], wantSmile)
	}
	wantM := []string{"m", "M"}
	if !slices.Equal(rev[`"\u24c2\ufe0f"`], wantM) {
		t.Errorf("rev m aliases = %v, want %v", rev[`"\u24c2\ufe0f"`], wantM)
	}

	src, err := createCodeMapSource("emoji", codeMap, rev)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), `":m:"`) || !strings.Contains(string(src), `"\u24c2\ufe0f"`) {
		t.Errorf("generated source missing :m: entry:\n%s", src)
	}
	if !strings.Contains(string(src), `package emoji`) {
		t.Errorf("generated source missing package declaration:\n%s", src)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "emoji_codemap.go")
	if err := writeFileAtomic(target, []byte("package emoji\n")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "package emoji\n" {
		t.Errorf("file content = %q, want %q", got, "package emoji\n")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Errorf("file perm = %o, want 644", info.Mode().Perm())
	}

	missingTarget := filepath.Join(dir, "missing", "emoji_codemap.go")
	if err := writeFileAtomic(missingTarget, []byte("x")); err == nil {
		t.Error("expected error writing to nonexistent directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "emoji_codemap.go" {
		t.Errorf("unexpected leftover files in %s: %v", dir, entries)
	}
}

func TestFetchURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			http.Error(w, "boom", http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	body, err := fetchURL(srv.URL + "/ok")
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %q, want %q", body, `{"ok":true}`)
	}
	if _, err := fetchURL(srv.URL + "/fail"); err == nil {
		t.Error("expected error on HTTP 500 response")
	}
}
