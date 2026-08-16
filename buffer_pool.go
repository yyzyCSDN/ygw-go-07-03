package audiowindow

// ScratchPool bounds temporary decode memory.
type ScratchPool struct {
	buffers chan []byte
}

func NewScratchPool(count, size int) *ScratchPool {
	pool := &ScratchPool{buffers: make(chan []byte, count)}
	for i := 0; i < count; i++ {
		pool.buffers <- make([]byte, size)
	}
	return pool
}

func (p *ScratchPool) Borrow() ([]byte, error) {
	select {
	case buffer := <-p.buffers:
		return buffer, nil
	default:
		return nil, ErrNoScratchBuffer
	}
}

func (p *ScratchPool) Release(buffer []byte) {
	select {
	case p.buffers <- buffer:
	default:
	}
}

// DecodeWithPool copies untrusted input into bounded scratch space before decoding.
func DecodeWithPool(encoded []byte, pool *ScratchPool) (Frame, error) {
	buffer, err := pool.Borrow()
	if err != nil {
		return Frame{}, err
	}
	defer pool.Release(buffer)
	if len(encoded) > len(buffer) {
		return Frame{}, ErrNoScratchBuffer
	}
	copy(buffer, encoded)
	return DecodeFrame(buffer[:len(encoded)])
}
