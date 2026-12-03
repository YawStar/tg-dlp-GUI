package ui

import "testing"

func TestParsePastedLinks(t *testing.T) {
	text := `
https://t.me/chan/10
t.me/chan/11, https://t.me/c/12345/9
https://t.me/CHAN/10
https://t.me/chan
https://example.com/chan/5
https://t.me/queued/1
`
	existing := map[string]bool{telegramLinkKeyOf("https://t.me/queued/1"): true}
	got := parsePastedLinks(text, existing)
	want := []string{"https://t.me/chan/10", "https://t.me/chan/11", "https://t.me/c/12345/9"}
	if len(got.Links) != len(want) {
		t.Fatalf("links = %v, want %v", got.Links, want)
	}
	for i := range want {
		if got.Links[i] != want[i] {
			t.Fatalf("link %d = %q, want %q", i, got.Links[i], want[i])
		}
	}
	if got.Duplicates != 1 || got.InQueue != 1 || got.Ignored != 2 {
		t.Fatalf("counts dup=%d queue=%d ignored=%d", got.Duplicates, got.InQueue, got.Ignored)
	}
}
