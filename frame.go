package audiowindow

import "time"

// Frame is a mono PCM block on a stream timeline.
type Frame struct {
	Sequence  int64
	Timestamp time.Duration
	Rate      int
	Samples   []int16
}

// Clone returns a frame whose samples can be changed independently.
func (f Frame) Clone() Frame {
	f.Samples = append([]int16(nil), f.Samples...)
	return f
}

// Duration reports the playback duration of the frame.
func (f Frame) Duration() time.Duration {
	if f.Rate <= 0 {
		return 0
	}
	return time.Duration(len(f.Samples)) * time.Second / time.Duration(f.Rate)
}

// Window is an immutable collection returned by the store.
type Window struct {
	Frames []Frame
}

func (w Window) SampleCount() int {
	total := 0
	for _, frame := range w.Frames {
		total += len(frame.Samples)
	}
	return total
}
