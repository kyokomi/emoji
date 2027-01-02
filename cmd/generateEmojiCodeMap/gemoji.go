package main

import (
	"encoding/json"
	"fmt"
)

const gemojiDBJsonURL = "https://raw.githubusercontent.com/github/gemoji/master/db/emoji.json"

// GemojiEmoji gemoji json parse struct
type GemojiEmoji struct {
	Aliases     []string `json:"aliases"`
	Description string   `json:"description"`
	Emoji       string   `json:"emoji"`
	Tags        []string `json:"tags"`
}

func createGemojiCodeMap() (map[string]string, error) {
	emojiFile, err := fetchURL(gemojiDBJsonURL)
	if err != nil {
		return nil, err
	}

	return parseGemojiCodeMap(emojiFile)
}

func parseGemojiCodeMap(emojiFile []byte) (map[string]string, error) {
	var gs []GemojiEmoji
	if err := json.Unmarshal(emojiFile, &gs); err != nil {
		return nil, err
	}

	emojiCodeMap := make(map[string]string)
	for _, gemoji := range gs {
		if !isValidEmojiValue(gemoji.Emoji) {
			continue
		}
		quoted := fmt.Sprintf("%+q", gemoji.Emoji)
		for _, a := range gemoji.Aliases {
			name, ok := normalizeShortName(a)
			if !ok {
				continue
			}
			emojiCodeMap[name] = quoted
		}
	}

	if len(emojiCodeMap) == 0 {
		return nil, fmt.Errorf("no valid emoji entries found in gemoji data")
	}

	return emojiCodeMap, nil
}
