package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const emojiDataJsonURL = "https://github.com/iamcal/emoji-data/raw/master/emoji.json"

// EmojiData json parse struct
type EmojiData struct {
	Unified     string `json:"unified"`
	ShortName   string `json:"short_name"`
	ObsoletedBy string `json:"obsoleted_by"`
}

func parseCodePoint(code string) (rune, error) {
	n, err := strconv.ParseUint(code, 16, 32)
	if err != nil {
		return 0, err
	}
	// WriteRune would silently replace invalid code points with U+FFFD.
	if !utf8.ValidRune(rune(n)) {
		return 0, fmt.Errorf("invalid Unicode code point U+%s", code)
	}
	return rune(n), nil
}

// UnifiedToChar renders a sequence of hyphen-separated hexadecimal code points.
func UnifiedToChar(unified string) (string, error) {
	codes := strings.Split(unified, "-")
	var sb strings.Builder
	for _, code := range codes {
		r, err := parseCodePoint(code)
		if err != nil {
			return "", err
		}
		sb.WriteRune(r)
	}
	return sb.String(), nil
}

func createEmojiDataCodeMap() (map[string]string, error) {
	res, err := http.Get(emojiDataJsonURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	emojiFile, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var data []EmojiData
	if err := json.Unmarshal(emojiFile, &data); err != nil {
		return nil, err
	}

	emojiCodeMap := make(map[string]string)
	for _, emoji := range data {
		if len(emoji.ShortName) == 0 || len(emoji.Unified) == 0 {
			continue
		}
		unified := emoji.Unified
		if len(emoji.ObsoletedBy) > 0 {
			unified = emoji.ObsoletedBy
		}
		unicode, err := UnifiedToChar(unified)
		if err != nil {
			return nil, err
		}
		unicode = fmt.Sprintf("%+q", strings.ToLower(unicode))
		emojiCodeMap[emoji.ShortName] = unicode
	}

	return emojiCodeMap, nil
}
