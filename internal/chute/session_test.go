package chute

import "testing"

func TestCloneSessionPreservesCount(t *testing.T) {
	src := NewLiveSession("silo-batch")
	src.Inc()
	src.Inc()
	src.Inc()

	// Fork a clone of the live session snapshot, including its batch count.
	clone := CloneSession(src)

	if got := clone.Value(); got != src.Value() {
		t.Fatalf("clone count %d != source %d (snapshot lost the batch count)", got, src.Value())
	}

	// Mutations on each side must not bleed across the fork: clone is an
	// independent snapshot, not a shared handle.
	src.Inc()
	if clone.Value() != 3 {
		t.Fatalf("clone snapshot drifted: got %d, want 3", clone.Value())
	}
	if src.Value() != 4 {
		t.Fatalf("source did not advance independently: got %d, want 4", src.Value())
	}
}
