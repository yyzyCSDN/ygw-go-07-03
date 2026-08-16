package audiowindow

import (
	"context"
	"time"
)

// ProcessFrames feeds a batch at a controlled cadence and respects cancellation.
// The first frame that the pipeline rejects is returned verbatim and processing
// stops, so later frames cannot be written past a failure. A fully accepted
// batch completes every frame.
func ProcessFrames(ctx context.Context, pipeline *Pipeline, frames []Frame, interval time.Duration) error {
	for index, frame := range frames {
		if index > 0 && interval > 0 {
			timer := time.NewTimer(interval)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					<-timer.C
				}
				return ctx.Err()
			case <-timer.C:
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := pipeline.Accept(frame); err != nil {
			return err
		}
	}
	return nil
}
