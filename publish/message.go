package publish

import "strings"

// tagNames matches publish-bot tagsHash: latin legacy tag → Russian hashtag.
var tagNames = map[string]string{
	"anime":         "аниме",
	"games":         "игры",
	"art":           "искусство",
	"business":      "бизнес",
	"music":         "музыка",
	"communication": "общение",
	"rp":            "roleplay",
	"policy":        "политика",
	"programming":   "программирование",
	"community":     "сообщество",
	"technologies":  "технологии",
	"films":         "фильмы",
	"humor":         "юмор",
	"more":          "другое",
}

const fixedHashtags = "#discord #дискорд #дискордсервера #серверадискорд"

// FormatMessage builds the wall/channel post publish-bot used to send.
func FormatMessage(name, description, id, legacyTags string) string {
	tags := formatTags(legacyTags)
	return "Дискорд Сервер \"" + name + "\"\n" +
		description + "\n\n" +
		"https://server-discord.com/" + id + "\n\n" +
		tags
}

func formatTags(legacy string) string {
	// publish-bot stripped the first "eighteen," substring, then split on commas.
	legacy = strings.Replace(legacy, "eighteen,", "", 1)
	parts := strings.Split(legacy, ",")
	var b strings.Builder
	for _, tag := range parts {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte('#')
		b.WriteString(tag)
		if ru, ok := tagNames[tag]; ok {
			b.WriteString(" #")
			b.WriteString(ru)
		}
	}
	if b.Len() > 0 {
		b.WriteByte(' ')
	}
	b.WriteString(fixedHashtags)
	return b.String()
}

func runeCount(s string) int {
	return len([]rune(s))
}

// ClipMessage keeps the link and hashtags, shortening the description so the
// post fits a channel limit (Telegram 4096, VK 16000).
func ClipMessage(name, description, id, legacyTags string, maxRunes int) string {
	full := FormatMessage(name, description, id, legacyTags)
	if maxRunes <= 0 || runeCount(full) <= maxRunes {
		return full
	}
	runes := []rune(description)
	lo, hi := 0, len(runes)
	best := ""
	for lo <= hi {
		mid := (lo + hi) / 2
		desc := string(runes[:mid])
		if mid < len(runes) {
			desc += "…"
		}
		candidate := FormatMessage(name, desc, id, legacyTags)
		if runeCount(candidate) <= maxRunes {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if best == "" {
		return clipRunes(FormatMessage(name, "", id, legacyTags), maxRunes)
	}
	return best
}

func clipRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	return string(r[:n-1]) + "…"
}
