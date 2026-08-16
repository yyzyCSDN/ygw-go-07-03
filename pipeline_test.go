package audiowindow

import "testing"

func TestPipelineAcceptAndWindow(t *testing.T) {
	store := &FrameStore{}
	hub := NewHub()
	seen := 0
	hub.Subscribe("meter", func(frame Frame) { seen += len(frame.Samples) })
	pipeline, err := NewPipeline(store, hub)
	if err != nil {
		t.Fatal(err)
	}
	for sequence := int64(1); sequence <= 3; sequence++ {
		if err := pipeline.Accept(Frame{Sequence: sequence, Rate: 48000, Samples: []int16{int16(sequence)}}); err != nil {
			t.Fatal(err)
		}
	}
	window, err := pipeline.Window(1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(window.Frames) != 3 || seen != 3 {
		t.Fatalf("got %d frames and %d observed samples", len(window.Frames), seen)
	}
}

func TestStoreRejectsSequenceRegression(t *testing.T) {
	store := &FrameStore{}
	frame := Frame{Sequence: 2, Rate: 16000, Samples: []int16{1}}
	if err := store.Append(frame); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(frame); err == nil {
		t.Fatal("expected duplicate sequence to be rejected")
	}
}

func TestHubRejectsNilSubscriber(t *testing.T) {
	hub := NewHub()
	if hub.Subscribe("disabled-meter", nil) {
		t.Fatal("nil frame handler was accepted as an active subscriber")
	}
	if got := hub.SubscriberCount(); got != 0 {
		t.Fatalf("subscriber count = %d after nil registration, want 0", got)
	}
	hub.Publish(Frame{Sequence: 1, Rate: 48000, Samples: []int16{1}})
}
