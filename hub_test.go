package audiowindow

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestHubRejectsNilHandler(t *testing.T) {
	hub := NewHub()

	if ok := hub.Subscribe("meter", nil); ok {
		t.Fatal("nil handler subscription should be rejected")
	}
	if count := hub.SubscriberCount(); count != 0 {
		t.Fatalf("nil handler leaked into subscriber count: got %d want 0", count)
	}

	// With the old code the nil callback was stored, so this dispatch panicked.
	// After the fix there are no subscribers, so publishing must be a no-op.
	hub.Publish(Frame{Sequence: 1, Timestamp: 10 * time.Millisecond, Rate: 48000, Samples: []int16{1, 2, 3}})
}

func TestHubDispatchesAfterRejectingNil(t *testing.T) {
	hub := NewHub()

	var observed int32
	handler := func(frame Frame) { atomic.AddInt32(&observed, int32(len(frame.Samples))) }

	if ok := hub.Subscribe("meter", nil); ok {
		t.Fatal("nil handler subscription should be rejected")
	}
	if ok := hub.Subscribe("meter", handler); !ok {
		t.Fatal("valid handler subscription should be accepted")
	}
	if count := hub.SubscriberCount(); count != 1 {
		t.Fatalf("subscriber count after one valid registration: got %d want 1", count)
	}

	hub.Publish(Frame{Sequence: 1, Rate: 48000, Samples: []int16{4, 5, 6}})

	if got := atomic.LoadInt32(&observed); got != 3 {
		t.Fatalf("valid handler observed %d samples, want 3", got)
	}
}
