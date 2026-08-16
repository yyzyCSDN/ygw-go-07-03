package audiowindow

import "fmt"

// ResampleNearest changes the sample rate using deterministic nearest-neighbour sampling.
func ResampleNearest(frame Frame, targetRate int) (Frame, error) {
	if err := ValidateFrame(frame); err != nil {
		return Frame{}, err
	}
	if targetRate <= 0 {
		return Frame{}, fmt.Errorf("%w: target rate", ErrInvalidFrame)
	}
	if targetRate == frame.Rate {
		// Same-rate path: keep the existing length and sample values, but hand
		// back a frame whose samples live in an independent buffer so callers
		// can mutate the returned frame (e.g. for a preview) without aliasing
		// the input frame.
		return frame.Clone(), nil
	}
	length := (len(frame.Samples)*targetRate + frame.Rate - 1) / frame.Rate
	output := make([]int16, length)
	for index := range output {
		source := index * frame.Rate / targetRate
		if source >= len(frame.Samples) {
			source = len(frame.Samples) - 1
		}
		output[index] = frame.Samples[source]
	}
	frame.Rate = targetRate
	frame.Samples = output
	return frame, nil
}
