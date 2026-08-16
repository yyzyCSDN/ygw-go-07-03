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

func TestSameRateResampleReturnsIndependentSamples(t *testing.T) {
	input := Frame{Sequence: 2, Rate: 48000, Samples: []int16{11, 22}}
	output, err := ResampleNearest(input, input.Rate)
	if err != nil {
		t.Fatal(err)
	}
	output.Samples[0] = 99
	if input.Samples[0] != 11 {
		t.Fatalf("input sample changed through resample output: got %d want 11", input.Samples[0])
	}
}
