package syntax

type syntaxSliceNegativeStepSubscript struct {
	syntaxBasicSubscript

	start        int
	end          int
	step         int
	startOmitted bool
	endOmitted   bool
}

func (s *syntaxSliceNegativeStepSubscript) getLoopStart(srcLength int) int {
	if s.startOmitted {
		return s.getNormalizedValue(srcLength-1, srcLength)
	}
	return s.getNormalizedValue(s.start, srcLength)
}

func (s *syntaxSliceNegativeStepSubscript) getLoopEnd(srcLength int) int {
	if s.endOmitted {
		return s.getNormalizedValue(-srcLength-1, srcLength)
	}
	return s.getNormalizedValue(s.end, srcLength)
}

func (s *syntaxSliceNegativeStepSubscript) getNormalizedValue(value int, srcLength int) int {
	if value >= srcLength {
		return srcLength - 1
	}
	if value < -srcLength-1 {
		return -1
	}
	if value < 0 {
		return value + srcLength
	}
	return value
}

func (s *syntaxSliceNegativeStepSubscript) getRange(
	srcLength int) (start, step, count int) {

	start, end := s.getLoopStart(srcLength), s.getLoopEnd(srcLength)
	if start <= end {
		return start, s.step, 0
	}
	step = -s.step
	return start, s.step, (start - end + step - 1) / step
}
