package audiowindow

import (
	"fmt"
	"sync"
)

// FrameStore retains frames in sequence order.
type FrameStore struct {
	mu     sync.RWMutex
	frames []Frame
}

func (s *FrameStore) Append(frame Frame) error {
	if err := ValidateFrame(frame); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if n := len(s.frames); n > 0 && frame.Sequence <= s.frames[n-1].Sequence {
		return fmt.Errorf("%w: got %d after %d", ErrSequenceConflict, frame.Sequence, s.frames[n-1].Sequence)
	}
	s.frames = append(s.frames, frame.Clone())
	return nil
}

// Range returns a deep copy so callers cannot mutate retained audio.
func (s *FrameStore) Range(from, to int64) (Window, error) {
	if err := validateWindowBounds(from, to); err != nil {
		return Window{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	frames := make([]Frame, 0, int(to-from))
	for _, frame := range s.frames {
		if frame.Sequence >= from && frame.Sequence < to {
			frames = append(frames, frame.Clone())
		}
	}
	if len(frames) == 0 {
		return Window{}, fmt.Errorf("%w: range [%d,%d)", ErrWindowNotFound, from, to)
	}
	return Window{Frames: frames}, nil
}

func (s *FrameStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.frames)
}
