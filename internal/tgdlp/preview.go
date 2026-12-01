package tgdlp

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// PreviewItem is one media item discovered by `tg-dlp dl --dry-run`.
type PreviewItem struct {
	MessageID string
	FileName  string
	Size      string
	URL       string
	Selected  bool
}

// MediaType classifies a preview item using its filename extension. The
// current dry-run output does not expose remote thumbnail URLs, so the UI uses
// type-specific visual placeholders until the CLI provides thumbnail data.
func (p PreviewItem) MediaType() string {
	name := strings.ToLower(path.Ext(p.FileName))
	switch name {
	case ".mp4", ".mkv", ".mov", ".avi", ".webm", ".m4v", ".mpeg", ".mpg":
		return "Video"
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".tif", ".tiff", ".heic":
		return "Image"
	case ".mp3", ".m4a", ".aac", ".flac", ".wav", ".ogg", ".opus", ".wma":
		return "Audio"
	case ".pdf", ".doc", ".docx", ".txt", ".rtf", ".xls", ".xlsx", ".ppt", ".pptx", ".zip", ".rar", ".7z":
		return "Document"
	default:
		return "Other"
	}
}

var (
	previewFileLine = regexp.MustCompile(`^File:\s*(.*?)\s*(?:\|\s*Size:\s*(.*))?$`)
	previewIDPrefix = regexp.MustCompile(`^(\d+)[_-]`)
	previewMediaID  = regexp.MustCompile(`(?i)^media[_-](\d+)(?:[_.-]|$)`)
	previewIDOnly   = regexp.MustCompile(`^(\d+)$`)
)

// ParsePreviewItems extracts media entries from the stable human-readable
// File: lines emitted by tg-dlp's dry-run mode. Entries without an identifiable
// Telegram message ID are ignored rather than generating an unsafe download URL.
func ParsePreviewItems(output, sourceURL string) []PreviewItem {
	seen := make(map[string]struct{})
	items := make([]PreviewItem, 0)
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		line = strings.TrimSpace(line)
		if marker := strings.Index(line, "File:"); marker >= 0 {
			line = strings.TrimSpace(line[marker:])
		}
		m := previewFileLine.FindStringSubmatch(line)
		if len(m) == 0 {
			continue
		}
		fileName := strings.TrimSpace(m[1])
		if fileName == "" {
			continue
		}
		id := messageIDFromFileName(fileName)
		if id == "" {
			continue
		}
		messageURL, err := MessageURLForID(sourceURL, id)
		if err != nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		size := ""
		if len(m) > 2 {
			size = strings.TrimSpace(m[2])
		}
		items = append(items, PreviewItem{
			MessageID: id,
			FileName:  path.Base(strings.ReplaceAll(fileName, "\\", "/")),
			Size:      size,
			URL:       messageURL,
		})
	}
	return items
}

func messageIDFromFileName(fileName string) string {
	base := path.Base(strings.ReplaceAll(fileName, "\\", "/"))
	stem := strings.TrimSuffix(base, path.Ext(base))
	if m := previewIDPrefix.FindStringSubmatch(stem); len(m) == 2 {
		return m[1]
	}
	if m := previewMediaID.FindStringSubmatch(stem); len(m) == 2 {
		return m[1]
	}
	if m := previewIDOnly.FindStringSubmatch(stem); len(m) == 2 {
		return m[1]
	}
	return ""
}

// MessageURLForID converts a public/private Telegram channel URL into a direct
// message URL. Invite links and unsupported URL shapes are rejected explicitly.
func MessageURLForID(sourceURL, messageID string) (string, error) {
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return "", fmt.Errorf("message ID is empty")
	}
	u, err := url.Parse(strings.TrimSpace(sourceURL))
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid Telegram URL")
	}
	host := strings.ToLower(u.Hostname())
	if host != "t.me" && host != "www.t.me" && host != "telegram.me" && host != "www.telegram.me" {
		return "", fmt.Errorf("unsupported Telegram URL host")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return "", fmt.Errorf("Telegram channel URL is missing")
	}
	if parts[0] == "s" {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("Telegram channel URL is missing")
	}
	if parts[0] == "c" {
		if len(parts) < 2 || parts[1] == "" {
			return "", fmt.Errorf("private channel URL is missing its channel ID")
		}
		return "https://t.me/c/" + url.PathEscape(parts[1]) + "/" + url.PathEscape(messageID), nil
	}
	if strings.HasPrefix(parts[0], "+") || strings.HasPrefix(parts[0], "joinchat") {
		return "", fmt.Errorf("invite links cannot be converted to individual message links; open the channel with a public or /c/ URL")
	}
	username := parts[0]
	if strings.HasPrefix(username, "@") {
		username = strings.TrimPrefix(username, "@")
	}
	if username == "" {
		return "", fmt.Errorf("Telegram channel username is missing")
	}
	return "https://t.me/" + url.PathEscape(username) + "/" + url.PathEscape(messageID), nil
}

// ReplaceDownloadURLs returns a copy of a `dl` argument list with all existing
// URL values replaced by repeated -u values for the selected media messages.
func ReplaceDownloadURLs(args, urls []string) []string {
	out := make([]string, 0, len(args)+len(urls)*2)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-u" || arg == "--url" {
			if i+1 < len(args) {
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, "-u=") || strings.HasPrefix(arg, "--url=") {
			continue
		}
		out = append(out, arg)
	}
	for _, u := range urls {
		if strings.TrimSpace(u) != "" {
			out = append(out, "-u", u)
		}
	}
	return out
}

// BuildPreviewArgs creates a non-destructive download preview command. The
// forced template puts the Telegram message ID first in each listed filename,
// allowing the GUI to create precise per-message URLs for selection.
func BuildPreviewArgs(args []string) []string {
	out := make([]string, 0, len(args)+3)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-t" || arg == "--template" {
			if i+1 < len(args) {
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, "-t=") || strings.HasPrefix(arg, "--template=") || arg == "--dry-run" || arg == "--auto-join" {
			continue
		}
		out = append(out, arg)
	}
	out = append(out, "-t", "{id}_{name}", "--dry-run")
	return out
}
