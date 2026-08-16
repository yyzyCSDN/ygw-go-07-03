package audiowindow

import "fmt"

const maxSamplesPerFrame = 192000

func ValidateFrame(frame Frame) error {
	if frame.Sequence < 0 {
		return fmt.Errorf("%w: negative sequence", ErrInvalidFrame)
	}
	if frame.Rate <= 0 {
		return fmt.Errorf("%w: sample rate must be positive", ErrInvalidFrame)
	}
	if len(frame.Samples) == 0 || len(frame.Samples) > maxSamplesPerFrame {
		return fmt.Errorf("%w: sample count %d", ErrInvalidFrame, len(frame.Samples))
	}
	return nil
}

func validateWindowBounds(from, to int64) error {
	if from < 0 || to <= from {
		return fmt.Errorf("%w: range [%d,%d)", ErrWindowNotFound, from, to)
	}
	return nil
}
