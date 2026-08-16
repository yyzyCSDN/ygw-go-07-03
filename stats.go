package audiowindow

// Statistics summarizes a window without retaining its sample slices.
type Statistics struct {
	Frames   int
	Samples  int
	Min      int16
	Max      int16
	FirstSeq int64
	LastSeq  int64
}

func Summarize(window Window) Statistics {
	stats := Statistics{Frames: len(window.Frames)}
	if len(window.Frames) == 0 {
		return stats
	}
	stats.FirstSeq = window.Frames[0].Sequence
	stats.LastSeq = window.Frames[len(window.Frames)-1].Sequence
	first := true
	for _, frame := range window.Frames {
		stats.Samples += len(frame.Samples)
		for _, sample := range frame.Samples {
			if first || sample < stats.Min {
				stats.Min = sample
			}
			if first || sample > stats.Max {
				stats.Max = sample
			}
			first = false
		}
	}
	return stats
}
