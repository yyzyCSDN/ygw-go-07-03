package audiowindow

import "sync"

type FrameHandler func(Frame)

// Hub broadcasts accepted frames to named subscribers.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[string]FrameHandler
}

func NewHub() *Hub {
	return &Hub{subscribers: make(map[string]FrameHandler)}
}

func (h *Hub) Subscribe(name string, handler FrameHandler) bool {
	if name == "" {
		return false
	}
	// A disabled meter resolves to a nil handler; reject it up front so the
	// empty callback is never stored and cannot inflate the subscriber count.
	if handler == nil {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subscribers[name] = handler
	return true
}

func (h *Hub) Unsubscribe(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, name)
}

func (h *Hub) Publish(frame Frame) {
	h.mu.RLock()
	handlers := make([]FrameHandler, 0, len(h.subscribers))
	for _, handler := range h.subscribers {
		handlers = append(handlers, handler)
	}
	h.mu.RUnlock()
	for _, handler := range handlers {
		handler(frame.Clone())
	}
}

func (h *Hub) SubscriberCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subscribers)
}
