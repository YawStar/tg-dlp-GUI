package ui

import (
	"testing"
	"time"
)

func TestParseSizeBytes(t *testing.T) {
	cases := map[string]int64{
		"10.50 MiB":            int64(10.5 * (1 << 20)),
		"1.00 MiB / 10.50 MiB": int64(10.5 * (1 << 20)),
		"512 KiB":              512 << 10,
		"2.5 GiB":              int64(2.5 * (1 << 30)),
		"12 files":             0,
		"":                     0,
	}
	for in, want := range cases {
		if got := parseSizeBytes(in); got != want {
			t.Errorf("parseSizeBytes(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestQueueSummaryText(t *testing.T) {
	start := time.Now().Add(-5 * time.Minute)
	items := []queuedTask{
		{status: "completed", sizeText: "1.00 GiB / 1.00 GiB", startedAt: start, finishedAt: start.Add(125 * time.Second)},
		{status: "completed", sizeText: "512.00 MiB", startedAt: start, finishedAt: start.Add(55 * time.Second)},
		{status: "failed", startedAt: start, finishedAt: start.Add(5 * time.Second)},
		{status: "waiting"},
		{status: "running"},
	}
	got := summarizeQueue(items).text()
	want := "2 completed · 1 running · 1 waiting · 1 failed · 1.50 GiB downloaded · 3m 05s"
	if got != want {
		t.Fatalf("summary = %q, want %q", got, want)
	}
	if summarizeQueue(nil).text() != "" {
		t.Fatal("empty queue must give an empty summary")
	}
}

func TestFormatElapsed(t *testing.T) {
	cases := map[time.Duration]string{
		45 * time.Second:               "45s",
		12*time.Minute + 4*time.Second: "12m 04s",
		time.Hour + 2*time.Minute:      "1h 02m",
	}
	for in, want := range cases {
		if got := formatElapsed(in); got != want {
			t.Errorf("formatElapsed(%v) = %q, want %q", in, got, want)
		}
	}
}
