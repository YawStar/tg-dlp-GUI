package ui

import (
	"net/url"
	"strings"
	"unicode"
)

// pastedLinks is the result of scanning pasted text for Telegram links.
type pastedLinks struct {
	Links      []string // new, unique links in the order they were pasted
	Duplicates int      // repeated inside the pasted text
	InQueue    int      // already present in the queue
	Ignored    int      // pieces of text that are not Telegram post links
}

// normalizeTelegramLink accepts one pasted token and returns the link to use
// (scheme added when missing), a case-insensitive key for duplicate checks and
// whether the token is a Telegram post link (t.me/<channel>/<id>,
// t.me/c/<id>/<id>, t.me/s/<channel>/<id>).
func normalizeTelegramLink(token string) (link, key string, ok bool) {
	t := strings.Trim(strings.TrimSpace(token), "<>()[]{}\"'`.,;")
	if t == "" {
		return "", "", false
	}
	if !strings.Contains(t, "://") {
		lower := strings.ToLower(t)
		if !strings.HasPrefix(lower, "t.me/") && !strings.HasPrefix(lower, "telegram.me/") &&
			!strings.HasPrefix(lower, "www.t.me/") && !strings.HasPrefix(lower, "www.telegram.me/") {
			return "", "", false
		}
		t = "https://" + t
	}
	u, err := url.Parse(t)
	if err != nil {
		return "", "", false
	}
	switch strings.ToLower(u.Hostname()) {
	case "t.me", "www.t.me", "telegram.me", "www.telegram.me":
	default:
		return "", "", false
	}
	path := strings.Trim(u.Path, "/")
	if path == "" || len(strings.Split(path, "/")) < 2 {
		return "", "", false // a channel page without a message id
	}
	return t, "t.me/" + strings.ToLower(path), true
}

// parsePastedLinks splits text on whitespace, commas and semicolons and keeps
// the unique Telegram links. existing holds keys (see telegramLinkKeyOf) of
// links that are already queued; those are counted but not returned.
func parsePastedLinks(text string, existing map[string]bool) pastedLinks {
	var res pastedLinks
	seen := make(map[string]bool)
	tokens := strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || r == ',' || r == ';'
	})
	for _, token := range tokens {
		link, key, ok := normalizeTelegramLink(token)
		if !ok {
			res.Ignored++
			continue
		}
		switch {
		case seen[key]:
			res.Duplicates++
		case existing[key]:
			seen[key] = true
			res.InQueue++
		default:
			seen[key] = true
			res.Links = append(res.Links, link)
		}
	}
	return res
}

// telegramLinkKeyOf returns the duplicate-check key of a stored URL, or "".
func telegramLinkKeyOf(raw string) string {
	if _, key, ok := normalizeTelegramLink(raw); ok {
		return key
	}
	return ""
}
