package audiowindow

import (
	"context"
	"errors"
	"testing"
)

func TestProcessFramesStopsAtRejectedFrame(t *testing.T) {
	store := &FrameStore{}
	pipeline, err := NewPipeline(store, NewHub())
	if err != nil {
		t.Fatal(err)
	}
	frames := []Frame{
		{Sequence: 1, Rate: 48000, Samples: []int16{1}},
		{Sequence: 1, Rate: 48000, Samples: []int16{2}},
		{Sequence: 2, Rate: 48000, Samples: []int16{3}},
	}

	err = ProcessFrames(context.Background(), pipeline, frames, 0)
	if !errors.Is(err, ErrSequenceConflict) {
		t.Fatalf("batch error = %v, want sequence conflict", err)
	}
	if got := store.Len(); got != 1 {
		t.Fatalf("stored %d frames after first rejection, want 1", got)
	}
}
