package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

const emojoV5DBJsonURL = "https://raw.githubusercontent.com/CodeFreezr/emojo/master/db/v5/emoji-v5.json"

// Emojo json parse struct
type Emojo struct {
	No          int    `json:"No"`
	Emoji       string `json:"Emoji"`
	Category    string `json:"Category"`
	SubCategory string `json:"SubCategory"`
	Unicode     string `json:"Unicode"`
	Name        string `json:"Name"`
	Tags        string `json:"Tags"`
	Shortcode   string `json:"Shortcode"`
}

func createEmojoCodeMap() (map[string]string, error) {
	emojiFile, err := fetchURL(emojoV5DBJsonURL)
	if err != nil {
		return nil, err
	}

	return parseEmojoCodeMap(emojiFile)
}

func parseEmojoCodeMap(emojiFile []byte) (map[string]string, error) {
	var gs []Emojo
	if err := json.Unmarshal(emojiFile, &gs); err != nil {
		return nil, err
	}

	emojiCodeMap := make(map[string]string)
	for _, gemoji := range gs {
		if !isValidEmojiValue(gemoji.Emoji) {
			continue
		}
		shortCode, ok := normalizeShortName(strings.Trim(gemoji.Shortcode, ":"))
		if !ok {
			continue
		}
		emojiCodeMap[shortCode] = fmt.Sprintf("%+q", gemoji.Emoji)
	}

	if len(emojiCodeMap) == 0 {
		return nil, fmt.Errorf("no valid emoji entries found in emojo v5 data")
	}

	return emojiCodeMap, nil
}
