package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const unicodeorgURL = "https://www.unicode.org/emoji/charts/emoji-list.html"

func createUnicodeorgMap() (map[string]string, error) {
	res, err := http.Get(unicodeorgURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("status code error: %d %s", res.StatusCode, res.Status)
	}

	return generateUnicodeorgCodeMap(res.Body)
}

// UnicodeorgEmoji unicode.org emoji
type UnicodeorgEmoji struct {
	No            int
	Code          string
	ShortName     string
	OtherKeywords []string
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

		unicodeEmoji := UnicodeorgEmoji{}
		unicodeEmoji.No, err = strconv.Atoi(cols[0])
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
		unicodeEmoji.Code = sb.String()
		shortName := strings.NewReplacer(shortNameReplaces...).Replace(cols[3])
		// The shortcode parser stops at any Unicode whitespace.
		unicodeEmoji.ShortName = strings.Join(strings.Fields(shortName), "_")
		if unicodeEmoji.ShortName == "" {
			return
		}
		unicodeEmoji.OtherKeywords = strings.Fields(cols[4])
		emojis = append(emojis, &unicodeEmoji)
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
