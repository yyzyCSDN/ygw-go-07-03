package audiowindow

// NormalizePeak scales a frame to the requested absolute peak.
func NormalizePeak(frame Frame, peak int16) (Frame, error) {
	if err := ValidateFrame(frame); err != nil {
		return Frame{}, err
	}
	if peak <= 0 {
		return Frame{}, ErrInvalidFrame
	}
	max := int32(0)
	for _, sample := range frame.Samples {
		value := int32(sample)
		if value < 0 {
			value = -value
		}
		if value > max {
			max = value
		}
	}
	result := frame.Clone()
	if max == 0 {
		return result, nil
	}
	for index, sample := range result.Samples {
		result.Samples[index] = int16(int32(sample) * int32(peak) / max)
	}
	return result, nil
}
