package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const unicodeorgURL = "https://www.unicode.org/emoji/charts/emoji-list.html"

func createUnicodeorgMap() (map[string]string, error) {
	data, err := fetchURL(unicodeorgURL)
	if err != nil {
		return nil, err
	}

	return generateUnicodeorgCodeMap(io.NopCloser(bytes.NewReader(data)))
}

// UnicodeorgEmoji unicode.org emoji
type UnicodeorgEmoji struct {
	No        int
	Code      string
	ShortName string
}

var shortNameReplaces = []string{
	":", "",
	",", "",
	"⊛", "", // \U+229B
	"“", "", // \U+201C
	"”", "", // \U+201D
}

func generateUnicodeorgCodeMap(body io.ReadCloser) (map[string]string, error) {
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	var emojis []*UnicodeorgEmoji
	doc.Find("table").First().Find("tr").Each(func(i int, selection *goquery.Selection) {
		var cols []string
		selection.Find("td").Each(func(j int, s *goquery.Selection) {
			cols = append(cols, s.Text())
		})

		if len(cols) != 5 {
			return
		}

		no, err := strconv.Atoi(cols[0])
		if err != nil {
			log.Println("ERROR: no", err)
			return
		}
		codes := strings.Fields(cols[1])
		if len(codes) == 0 {
			return
		}
		var sb strings.Builder
		for _, code := range codes {
			r, err := parseCodePoint(strings.TrimPrefix(code, "U+"))
			if err != nil {
				log.Println("ERROR: code", err)
				return
			}
			sb.WriteRune(r)
		}
		emojiCode := sb.String()
		if !isValidEmojiValue(emojiCode) {
			return
		}
		shortName := strings.NewReplacer(shortNameReplaces...).Replace(cols[3])
		normalizedName, ok := normalizeShortName(shortName)
		if !ok {
			return
		}
		emojis = append(emojis, &UnicodeorgEmoji{
			No:        no,
			Code:      emojiCode,
			ShortName: normalizedName,
		})
	})

	if len(emojis) == 0 {
		return nil, fmt.Errorf("no valid emoji rows found in Unicode chart")
	}

	emojiCodeMap := make(map[string]string)
	for _, emoji := range emojis {
		emojiCodeMap[emoji.ShortName] = fmt.Sprintf("%+q", emoji.Code)
	}

	return emojiCodeMap, nil
}
