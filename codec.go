package audiowindow

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"time"
)

const encodedHeaderSize = 8 + 8 + 4 + 4

func EncodeFrame(frame Frame) ([]byte, error) {
	if err := ValidateFrame(frame); err != nil {
		return nil, err
	}
	buf := bytes.NewBuffer(make([]byte, 0, encodedHeaderSize+len(frame.Samples)*2+4))
	for _, value := range []any{frame.Sequence, int64(frame.Timestamp), int32(frame.Rate), uint32(len(frame.Samples))} {
		if err := binary.Write(buf, binary.LittleEndian, value); err != nil {
			return nil, fmt.Errorf("encode frame header: %w", err)
		}
	}
	if err := binary.Write(buf, binary.LittleEndian, frame.Samples); err != nil {
		return nil, fmt.Errorf("encode frame samples: %w", err)
	}
	checksum := crc32.ChecksumIEEE(buf.Bytes())
	if err := binary.Write(buf, binary.LittleEndian, checksum); err != nil {
		return nil, fmt.Errorf("encode frame checksum: %w", err)
	}
	return buf.Bytes(), nil
}

func DecodeFrame(encoded []byte) (Frame, error) {
	if len(encoded) < encodedHeaderSize+4 {
		return Frame{}, fmt.Errorf("decode header: %w", ErrTruncatedFrame)
	}
	reader := bytes.NewReader(encoded)
	var sequence, timestamp int64
	var rate int32
	var count uint32
	for _, value := range []any{&sequence, &timestamp, &rate, &count} {
		if err := binary.Read(reader, binary.LittleEndian, value); err != nil {
			return Frame{}, fmt.Errorf("decode header: %w", ErrTruncatedFrame)
		}
	}
	if count == 0 || count > maxSamplesPerFrame {
		return Frame{}, fmt.Errorf("%w: encoded sample count %d", ErrInvalidFrame, count)
	}
	expected := encodedHeaderSize + int(count)*2 + 4
	if len(encoded) < expected {
		return Frame{}, fmt.Errorf("decode samples: %w", ErrTruncatedFrame)
	}
	if len(encoded) != expected {
		return Frame{}, fmt.Errorf("%w: trailing bytes", ErrInvalidFrame)
	}
	want := binary.LittleEndian.Uint32(encoded[expected-4:])
	if got := crc32.ChecksumIEEE(encoded[:expected-4]); got != want {
		return Frame{}, fmt.Errorf("%w: got %08x want %08x", ErrChecksumMismatch, got, want)
	}
	samples := make([]int16, count)
	if err := binary.Read(io.LimitReader(reader, int64(count)*2), binary.LittleEndian, samples); err != nil {
		return Frame{}, fmt.Errorf("decode samples: %w", ErrTruncatedFrame)
	}
	frame := Frame{Sequence: sequence, Timestamp: time.Duration(timestamp), Rate: int(rate), Samples: samples}
	if err := ValidateFrame(frame); err != nil {
		return Frame{}, err
	}
	return frame, nil
}
