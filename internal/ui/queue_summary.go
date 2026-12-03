package ui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// queueTotals is the numbers shown in the Queue summary line.
type queueTotals struct {
	Completed int
	Failed    int
	Skipped   int
	Waiting   int
	Running   int
	Bytes     int64         // total size of completed downloads
	Elapsed   time.Duration // working time of completed and failed tasks
}

// summarizeQueue counts the cards by status and adds up the size and working
// time of the finished ones.
func summarizeQueue(items []queuedTask) queueTotals {
	var t queueTotals
	for _, item := range items {
		switch item.status {
		case "completed":
			t.Completed++
			t.Bytes += parseSizeBytes(item.sizeText)
		case "failed":
			t.Failed++
		case "skipped":
			t.Skipped++
		case "running", "paused":
			t.Running++
		default:
			t.Waiting++
		}
		if (item.status == "completed" || item.status == "failed") &&
			!item.startedAt.IsZero() && item.finishedAt.After(item.startedAt) {
			t.Elapsed += item.finishedAt.Sub(item.startedAt)
		}
	}
	return t
}

// text is the one-line summary, for example
// "6 completed · 1 failed · 3 waiting · 2.31 GiB downloaded · 12m 04s".
// It is empty for an empty queue.
func (t queueTotals) text() string {
	var parts []string
	add := func(n int, label string) {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, label))
		}
	}
	add(t.Completed, "completed")
	add(t.Running, "running")
	add(t.Waiting, "waiting")
	add(t.Failed, "failed")
	add(t.Skipped, "skipped")
	if t.Bytes > 0 {
		parts = append(parts, formatBytes(t.Bytes)+" downloaded")
	}
	if t.Elapsed >= time.Second {
		parts = append(parts, formatElapsed(t.Elapsed))
	}
	return strings.Join(parts, " · ")
}

// tail is appended to the "queue finished" notification, for example
// " 2.31 GiB downloaded in 12m 04s." (empty when there is nothing to add).
func (t queueTotals) tail() string {
	var parts []string
	if t.Bytes > 0 {
		parts = append(parts, formatBytes(t.Bytes)+" downloaded")
	}
	if t.Elapsed >= time.Second {
		parts = append(parts, "in "+formatElapsed(t.Elapsed))
	}
	if len(parts) == 0 {
		return ""
	}
	return " " + strings.Join(parts, " ") + "."
}

var sizeTokenRE = regexp.MustCompile(`(?i)([0-9]+(?:\.[0-9]+)?)\s*([KMGT]?i?B)\b`)

// parseSizeBytes reads a size such as "10.51 MiB" or "1.00 MiB / 10.51 MiB".
// With several sizes the last one is used (the total). Unparseable text is 0.
func parseSizeBytes(text string) int64 {
	matches := sizeTokenRE.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return 0
	}
	m := matches[len(matches)-1]
	value, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0
	}
	unit := strings.ToUpper(m[2])
	mult := float64(1)
	switch {
	case strings.HasPrefix(unit, "K"):
		mult = 1 << 10
	case strings.HasPrefix(unit, "M"):
		mult = 1 << 20
	case strings.HasPrefix(unit, "G"):
		mult = 1 << 30
	case strings.HasPrefix(unit, "T"):
		mult = 1 << 40
	}
	return int64(value * mult)
}

// formatBytes prints a byte count with binary units, like tg-dlp does.
func formatBytes(n int64) string {
	const (
		kib = 1 << 10
		mib = 1 << 20
		gib = 1 << 30
		tib = 1 << 40
	)
	switch {
	case n >= tib:
		return fmt.Sprintf("%.2f TiB", float64(n)/tib)
	case n >= gib:
		return fmt.Sprintf("%.2f GiB", float64(n)/gib)
	case n >= mib:
		return fmt.Sprintf("%.1f MiB", float64(n)/mib)
	case n >= kib:
		return fmt.Sprintf("%.0f KiB", float64(n)/kib)
	}
	return fmt.Sprintf("%d B", n)
}

// formatElapsed prints a duration as "45s", "12m 04s" or "1h 02m".
func formatElapsed(d time.Duration) string {
	secs := int(d.Round(time.Second) / time.Second)
	switch {
	case secs >= 3600:
		return fmt.Sprintf("%dh %02dm", secs/3600, (secs%3600)/60)
	case secs >= 60:
		return fmt.Sprintf("%dm %02ds", secs/60, secs%60)
	}
	return fmt.Sprintf("%ds", secs)
}
