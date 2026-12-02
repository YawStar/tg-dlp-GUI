package tgdlp

import "testing"

func TestParsePreviewItems(t *testing.T) {
	output := "" +
		"[info] Resolving username 'sample'...\n" +
		"File: media_3801.mp4 | Size: 41.08 MiB\n" +
		"File: 3802_photo.jpg | Size: 2.5 MiB\n" +
		"File: no-id-name.jpg | Size: 10 KiB\n" +
		"File: media_3801.mp4 | Size: 41.08 MiB\n"
	items := ParsePreviewItems(output, "https://t.me/sample")
	if len(items) != 2 {
		t.Fatalf("expected 2 parsed items, got %d: %#v", len(items), items)
	}
	if items[0].MessageID != "3801" || items[0].URL != "https://t.me/sample/3801" {
		t.Fatalf("unexpected first item: %#v", items[0])
	}
	if items[1].MessageID != "3802" || items[1].Size != "2.5 MiB" {
		t.Fatalf("unexpected second item: %#v", items[1])
	}
}

func TestMessageURLForID(t *testing.T) {
	tests := []struct{ source, want string }{
		{"https://t.me/channel/10", "https://t.me/channel/3801"},
		{"https://t.me/s/channel/10", "https://t.me/channel/3801"},
		{"https://t.me/c/123456/10", "https://t.me/c/123456/3801"},
	}
	for _, tt := range tests {
		got, err := MessageURLForID(tt.source, "3801")
		if err != nil || got != tt.want {
			t.Fatalf("MessageURLForID(%q): got %q, err %v; want %q", tt.source, got, err, tt.want)
		}
	}
	if _, err := MessageURLForID("https://t.me/+invitehash", "3801"); err == nil {
		t.Fatal("expected invite link to be rejected")
	}
}

func TestBuildPreviewArgsForcesIDTemplateAndDryRun(t *testing.T) {
	got := BuildPreviewArgs([]string{"dl", "-u", "https://t.me/x", "-t", "{name}", "--dry-run", "--auto-join", "--proxy", "http://127.0.0.1:7890"})
	want := []string{"dl", "-u", "https://t.me/x", "--proxy", "http://127.0.0.1:7890", "-t", "{id}_{name}", "--dry-run"}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	}
}

func TestReplaceDownloadURLsReplacesOnlyOldURLs(t *testing.T) {
	got := ReplaceDownloadURLs([]string{"dl", "-u", "https://t.me/x", "-d", "downloads", "--dry-run"}, []string{"https://t.me/x/1", "https://t.me/x/2"})
	want := []string{"dl", "-d", "downloads", "--dry-run", "-u", "https://t.me/x/1", "-u", "https://t.me/x/2"}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	}
}

func TestPreviewItemMediaType(t *testing.T) {
	cases := []struct{ name, want string }{
		{"clip.mp4", "Video"},
		{"photo.JPG", "Image"},
		{"voice.ogg", "Audio"},
		{"report.pdf", "Document"},
		{"archive.bin", "Other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := (PreviewItem{FileName: tc.name}).MediaType()
			if got != tc.want {
				t.Fatalf("MediaType() = %q, want %q", got, tc.want)
			}
		})
	}
}
