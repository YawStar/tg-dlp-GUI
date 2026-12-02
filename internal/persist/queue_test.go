package persist

import (
	"reflect"
	"testing"
)

func TestQueuePersistenceRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	want := []QueueTask{{
		Title:  "Download (dl)",
		Args:   []string{"dl", "-u", "https://t.me/example/123", "-d", "downloads"},
		Target: "https://t.me/example/123",
		Form: FormProfile{
			Primary:   "https://t.me/example/123",
			Secondary: "downloads",
			Checks:    map[string]bool{"skip_same": true},
		},
	}}
	if err := SaveQueue(want); err != nil {
		t.Fatalf("SaveQueue() error = %v", err)
	}
	got, err := LoadQueue()
	if err != nil {
		t.Fatalf("LoadQueue() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadQueue() = %#v, want %#v", got, want)
	}
	if err := SaveQueue(nil); err != nil {
		t.Fatalf("SaveQueue(nil) error = %v", err)
	}
	got, err = LoadQueue()
	if err != nil {
		t.Fatalf("LoadQueue() after clear error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("LoadQueue() after clear = %#v, want empty", got)
	}
}
