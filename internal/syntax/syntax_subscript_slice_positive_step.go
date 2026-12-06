package syntax

type syntaxSlicePositiveStepSubscript struct {
	syntaxBasicSubscript

	start        int
	end          int
	step         int
	startOmitted bool
	endOmitted   bool
}

func (s *syntaxSlicePositiveStepSubscript) getLoopStart(srcLength int) int {
	if s.startOmitted {
		return s.getNormalizedValue(0, srcLength)
	}
	return s.getNormalizedValue(s.start, srcLength)
}

func (s *syntaxSlicePositiveStepSubscript) getLoopEnd(srcLength int) int {
	if s.endOmitted {
		return s.getNormalizedValue(srcLength, srcLength)
	}
	return s.getNormalizedValue(s.end, srcLength)
}

func (s *syntaxSlicePositiveStepSubscript) getNormalizedValue(value int, srcLength int) int {
	if value >= srcLength {
		return srcLength
	}
	if value < -srcLength {
		return 0
	}
	if value < 0 {
		return value + srcLength
	}
	return value
}

func (s *syntaxSlicePositiveStepSubscript) getRange(
	srcLength int) (start, step, count int) {

	if s.step == 0 {
		return 0, 0, 0
	}
	start, end := s.getLoopStart(srcLength), s.getLoopEnd(srcLength)
	if end <= start {
		return start, s.step, 0
	}
	return start, s.step, (end - start + s.step - 1) / s.step
}
