package audiowindow

import "fmt"

// Pipeline validates, stores, and publishes incoming frames.
type Pipeline struct {
	store *FrameStore
	hub   *Hub
}

func NewPipeline(store *FrameStore, hub *Hub) (*Pipeline, error) {
	if store == nil || hub == nil {
		return nil, fmt.Errorf("pipeline dependencies: %w", ErrInvalidFrame)
	}
	return &Pipeline{store: store, hub: hub}, nil
}

func (p *Pipeline) Accept(frame Frame) error {
	if err := p.store.Append(frame); err != nil {
		return err
	}
	p.hub.Publish(frame)
	return nil
}

func (p *Pipeline) Window(from, to int64) (Window, error) {
	return p.store.Range(from, to)
}
