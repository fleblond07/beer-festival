package main

import (
	"strings"
	"time"
)

const maxSlugLength = 80

var slugTransliterations = map[rune]string{
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'ā': "a",
	'æ': "ae",
	'ç': "c", 'ć': "c", 'č': "c",
	'ď': "d", 'đ': "d",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e", 'ē': "e", 'ė': "e", 'ę': "e", 'ě': "e",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i", 'ī': "i", 'į': "i",
	'ł': "l",
	'ñ': "n", 'ń': "n", 'ň': "n",
	'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o", 'ō': "o",
	'œ': "oe",
	'ŕ': "r", 'ř': "r",
	'ś': "s", 'š': "s", 'ş': "s",
	'ß': "ss",
	'ť': "t",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u", 'ū': "u", 'ů': "u",
	'ý': "y", 'ÿ': "y",
	'ź': "z", 'ż': "z", 'ž': "z",
}

func ConvertTime(date string) (time.Time, error) {
	return time.Parse(DefaultTimeFormat, date)
}

func Slugify(value string) string {
	var builder strings.Builder
	pendingDash := false

	for _, r := range strings.ToLower(value) {
		var chunk string
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			chunk = string(r)
		default:
			chunk = slugTransliterations[r]
		}

		if chunk == "" {
			pendingDash = builder.Len() > 0
			continue
		}

		if pendingDash {
			builder.WriteByte('-')
			pendingDash = false
		}
		builder.WriteString(chunk)
	}

	slug := builder.String()
	if len(slug) > maxSlugLength {
		slug = slug[:maxSlugLength]
		if cut := strings.LastIndexByte(slug, '-'); cut > 0 {
			slug = slug[:cut]
		}
	}

	return strings.Trim(slug, "-")
}
