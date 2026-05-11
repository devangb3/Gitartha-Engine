package ingest

import "testing"

func TestStableVerseID(t *testing.T) {
	first := stableVerseID(2, 47)
	second := stableVerseID(2, 47)
	other := stableVerseID(2, 48)

	if first != second {
		t.Fatalf("expected stable ID for same verse, got %q and %q", first, second)
	}
	if first == other {
		t.Fatalf("expected different IDs for different verses, got %q", first)
	}
}
