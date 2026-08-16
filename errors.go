package audiowindow

import "errors"

var (
	ErrInvalidFrame     = errors.New("invalid audio frame")
	ErrSequenceConflict = errors.New("frame sequence conflict")
	ErrTruncatedFrame   = errors.New("truncated encoded frame")
	ErrChecksumMismatch = errors.New("audio frame checksum mismatch")
	ErrWindowNotFound   = errors.New("audio window not found")
	ErrNoScratchBuffer  = errors.New("no scratch buffer available")
)
