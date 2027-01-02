package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"time"
	"unicode/utf8"
)

var (
	pkgName    string
	fileName   string
	httpClient = &http.Client{Timeout: 30 * time.Second}
)

func init() {
	log.SetFlags(log.Llongfile)

	flag.StringVar(&pkgName, "pkg", "emoji", "output package")
	flag.StringVar(&fileName, "o", "../../emoji_codemap.go", "output file")
}

func fetchURL(url string) ([]byte, error) {
	res, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: unexpected status %d %s", url, res.StatusCode, res.Status)
	}

	return io.ReadAll(res.Body)
}

func normalizeShortName(raw string) (string, bool) {
	// The shortcode parser stops at any Unicode whitespace and uses ':' as a delimiter.
	name := strings.Join(strings.Fields(raw), "_")
	if name == "" || strings.ContainsRune(name, ':') {
		return "", false
	}
	return name, true
}

func isValidEmojiValue(s string) bool {
	return s != "" && utf8.ValidString(s) && !strings.ContainsRune(s, '\uFFFD')
}

// TemplateData emoji_codemap.go template
type TemplateData struct {
	PkgName    string
	CodeMap    map[string]string
	RevCodeMap map[string][]string
}

const templateMapCode = `
package {{.PkgName}}

import (
	"sync"
)

// NOTE: THIS FILE WAS PRODUCED BY THE
// EMOJICODEMAP CODE GENERATION TOOL (github.com/kyokomi/emoji/cmd/generateEmojiCodeMap)
// DO NOT EDIT

var emojiCodeMap map[string]string
var emojiCodeMapInitOnce = sync.Once{}

func emojiCode() map[string]string {
	emojiCodeMapInitOnce.Do(func() {
		emojiCodeMap = map[string]string{
			{{range $key, $val := .CodeMap}}":{{$key}}:": {{$val}},
		{{end}}}
	})
	return emojiCodeMap
}

var emojiRevCodeMap map[string][]string
var emojiRevCodeMapInitOnce = sync.Once{}

func emojiRevCode() map[string][]string {
	emojiRevCodeMapInitOnce.Do(func() {
		emojiRevCodeMap = map[string][]string{
			{{range $key, $val := .RevCodeMap}} {{$key}}: { {{range $val}} ":{{.}}:", {{end}} },
		{{end}}}
	})
	return emojiRevCodeMap
}
`

func buildRevCodeMap(emojiCodeMap map[string]string) map[string][]string {
	emojiRevCodeMap := make(map[string][]string)
	for shortName, unicode := range emojiCodeMap {
		emojiRevCodeMap[unicode] = append(emojiRevCodeMap[unicode], shortName)
	}

	// ensure deterministic ordering for aliases
	// (case-insensitive, lowercase first so NormalizeShortCode keeps returning lowercase aliases)
	for _, value := range emojiRevCodeMap {
		sort.Slice(value, func(i, j int) bool {
			if len(value[i]) != len(value[j]) {
				return len(value[i]) < len(value[j])
			}
			li, lj := strings.ToLower(value[i]), strings.ToLower(value[j])
			if li == lj {
				return value[i] > value[j]
			}
			return li < lj
		})
	}

	return emojiRevCodeMap
}

func createCodeMap() (map[string]string, map[string][]string, error) {
	log.Printf("creating gemoji code map")
	emojiCodeMap, err := createGemojiCodeMap()
	if err != nil {
		return nil, nil, err
	}

	log.Printf("creating emojo code map")
	emojoCodeMap, err := createEmojoCodeMap()
	if err != nil {
		return nil, nil, err
	}
	for k, v := range emojoCodeMap {
		emojiCodeMap[k] = v
	}

	log.Printf("creating unicode code map")
	unicodeorgCodeMap, err := createUnicodeorgMap()
	if err != nil {
		return nil, nil, err
	}
	for k, v := range unicodeorgCodeMap {
		emojiCodeMap[k] = v
	}

	log.Printf("creating emoji code map")
	emojiDataCodeMap, err := createEmojiDataCodeMap()
	if err != nil {
		return nil, nil, err
	}
	for k, v := range emojiDataCodeMap {
		emojiCodeMap[k] = v
	}

	log.Printf("creating reverse emoji code map")
	emojiRevCodeMap := buildRevCodeMap(emojiCodeMap)

	return emojiCodeMap, emojiRevCodeMap, nil
}

func createCodeMapSource(pkgName string, emojiCodeMap map[string]string, emojiRevCodeMap map[string][]string) ([]byte, error) {
	// Template GenerateSource

	var buf bytes.Buffer
	t := template.Must(template.New("template").Parse(templateMapCode))
	if err := t.Execute(&buf, TemplateData{PkgName: pkgName, CodeMap: emojiCodeMap, RevCodeMap: emojiRevCodeMap}); err != nil {
		return nil, err
	}

	// gofmt

	bts, err := format.Source(buf.Bytes())
	if err != nil {
		fmt.Print(buf.String())
		return nil, fmt.Errorf("gofmt: %s", err)
	}

	return bts, nil
}

func writeFileAtomic(path string, data []byte) (retErr error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".emoji_codemap_*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	closed := false
	defer func() {
		if !closed {
			_ = tmp.Close()
		}
		if retErr != nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	closed = true

	return os.Rename(tmpName, path)
}

func main() {
	flag.Parse()

	emojiCodeMap, emojiRevCodeMap, err := createCodeMap()
	if err != nil {
		log.Fatalln(err)
	}

	codeMapSource, err := createCodeMapSource(pkgName, emojiCodeMap, emojiRevCodeMap)
	if err != nil {
		log.Fatalln(err)
	}

	if err := writeFileAtomic(fileName, codeMapSource); err != nil {
		log.Fatalln(err)
	}
}
