package audiowindow

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func newTestPipeline(t *testing.T) (*Pipeline, *FrameStore) {
	t.Helper()
	store := &FrameStore{}
	hub := NewHub()
	pipeline, err := NewPipeline(store, hub)
	if err != nil {
		t.Fatal(err)
	}
	return pipeline, store
}

func TestProcessFramesAcceptsFullBatch(t *testing.T) {
	pipeline, store := newTestPipeline(t)
	var published int32
	pipeline.hub.Subscribe("meter", func(frame Frame) {
		atomic.AddInt32(&published, 1)
	})
	frames := []Frame{
		{Sequence: 1, Rate: 16000, Samples: []int16{1}},
		{Sequence: 2, Rate: 16000, Samples: []int16{2}},
		{Sequence: 3, Rate: 16000, Samples: []int16{3}},
	}
	if err := ProcessFrames(context.Background(), pipeline, frames, 0); err != nil {
		t.Fatalf("expected clean batch, got %v", err)
	}
	if got := store.Len(); got != len(frames) {
		t.Fatalf("store len = %d, want %d", got, len(frames))
	}
	if got := atomic.LoadInt32(&published); int(got) != len(frames) {
		t.Fatalf("published = %d, want %d", got, len(frames))
	}
	window, err := pipeline.Window(1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(window.Frames) != len(frames) {
		t.Fatalf("window frames = %d, want %d", len(window.Frames), len(frames))
	}
}

func TestProcessFramesStopsOnFirstFailure(t *testing.T) {
	pipeline, store := newTestPipeline(t)
	var published int32
	pipeline.hub.Subscribe("meter", func(frame Frame) {
		atomic.AddInt32(&published, 1)
	})
	frames := []Frame{
		{Sequence: 1, Rate: 16000, Samples: []int16{1}},
		{Sequence: 1, Rate: 16000, Samples: []int16{2}}, // duplicate sequence conflict
		{Sequence: 2, Rate: 16000, Samples: []int16{3}},  // must NOT be written
	}
	err := ProcessFrames(context.Background(), pipeline, frames, 0)
	if err == nil {
		t.Fatal("expected sequence conflict, got nil")
	}
	if !errors.Is(err, ErrSequenceConflict) {
		t.Fatalf("expected ErrSequenceConflict, got %v", err)
	}
	if got := store.Len(); got != 1 {
		t.Fatalf("store len = %d, want 1 (only first frame)", got)
	}
	if got := atomic.LoadInt32(&published); got != 1 {
		t.Fatalf("published = %d, want 1 (duplicate must not be broadcast)", got)
	}
	window, err := pipeline.Window(2, 3)
	if !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("expected ErrWindowNotFound for seq 2, got %v", err)
	}
	_ = window
}

func TestProcessFramesReturnsFailureVerbatim(t *testing.T) {
	pipeline, store := newTestPipeline(t)
	if err := store.Append(Frame{Sequence: 5, Rate: 16000, Samples: []int16{1}}); err != nil {
		t.Fatal(err)
	}

	bad := Frame{Sequence: 5, Rate: 0, Samples: []int16{1}} // invalid rate
	frames := []Frame{
		{Sequence: 6, Rate: 16000, Samples: []int16{2}}, // accepted before the failure
		bad,                                               // fails validation, returned verbatim
		{Sequence: 7, Rate: 16000, Samples: []int16{3}},  // must NOT be written
	}
	err := ProcessFrames(context.Background(), pipeline, frames, 0)
	if err == nil {
		t.Fatal("expected validation failure, got nil")
	}
	if !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("expected ErrInvalidFrame, got %v", err)
	}
	// The pre-existing frame and the one accepted before the failure remain;
	// the bad frame and the following one must not be written.
	if got := store.Len(); got != 2 {
		t.Fatalf("store len = %d, want 2", got)
	}
	if _, err := pipeline.Window(7, 8); !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("expected seq 7 to be absent, got %v", err)
	}
}

func TestProcessFramesRespectsCancellation(t *testing.T) {
	pipeline, _ := newTestPipeline(t)
	frames := []Frame{
		{Sequence: 1, Rate: 16000, Samples: []int16{1}},
		{Sequence: 2, Rate: 16000, Samples: []int16{2}},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ProcessFrames(ctx, pipeline, frames, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestProcessFramesHonoursCadenceCancellation(t *testing.T) {
	pipeline, _ := newTestPipeline(t)
	frames := []Frame{
		{Sequence: 1, Rate: 16000, Samples: []int16{1}},
		{Sequence: 2, Rate: 16000, Samples: []int16{2}},
		{Sequence: 3, Rate: 16000, Samples: []int16{3}},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	err := ProcessFrames(ctx, pipeline, frames, time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}
