package audiowindow

import (
	"reflect"
	"testing"
	"time"
)

func TestCodecRoundTrip(t *testing.T) {
	want := Frame{Sequence: 7, Timestamp: 40 * time.Millisecond, Rate: 48000, Samples: []int16{-10, 0, 12}}
	encoded, err := EncodeFrame(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeFrame(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip mismatch: got %+v want %+v", got, want)
	}
}

func TestResampleNearest(t *testing.T) {
	frame := Frame{Sequence: 1, Rate: 2, Samples: []int16{10, 20}}
	got, err := ResampleNearest(frame, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Samples, []int16{10, 10, 20, 20}) {
		t.Fatalf("unexpected samples: %v", got.Samples)
	}
}

// TestResampleNearestSameRateIndependence guards the same-sample-rate path:
// routing a 48 kHz frame through a 48 kHz target must hand back a frame whose
// samples can be edited (e.g. for a preview) without mutating the input frame,
// while preserving the resampling length and identity sampling rule.
func TestResampleNearestSameRateIndependence(t *testing.T) {
	frame := Frame{
		Sequence:  42,
		Timestamp: 17 * time.Millisecond,
		Rate:      48000,
		Samples:   []int16{-100, -1, 0, 1, 100, 32000},
	}
	got, err := ResampleNearest(frame, 48000)
	if err != nil {
		t.Fatal(err)
	}

	// Length and sample values follow the existing resampling rules: for a
	// same-rate target the length equals the input length and each output
	// sample maps one-to-one onto the input sample (identity sampling).
	if len(got.Samples) != len(frame.Samples) {
		t.Fatalf("length not preserved: got %d want %d", len(got.Samples), len(frame.Samples))
	}
	if !reflect.DeepEqual(got.Samples, frame.Samples) {
		t.Fatalf("samples not preserved: got %v want %v", got.Samples, frame.Samples)
	}
	if got.Rate != frame.Rate || got.Sequence != frame.Sequence || got.Timestamp != frame.Timestamp {
		t.Fatalf("metadata not preserved: got %+v want rate=%d sequence=%d timestamp=%v",
			got, frame.Rate, frame.Sequence, frame.Timestamp)
	}

	// The returned frame must own its samples: mutating it for a preview must
	// not leak back into the input frame.
	got.Samples[0] = 12345
	got.Samples[len(got.Samples)-1] = -12345
	if frame.Samples[0] != -100 || frame.Samples[len(frame.Samples)-1] != 32000 {
		t.Fatalf("input frame was aliased by editing the returned frame: input=%v", frame.Samples)
	}
}
