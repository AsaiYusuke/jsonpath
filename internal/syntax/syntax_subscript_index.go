package syntax

type syntaxIndexSubscript struct {
	syntaxBasicSubscript

	number    int
	isOmitted bool
}

func (i *syntaxIndexSubscript) getIndex(srcLength int) int {
	if i.number >= srcLength {
		return -1
	}

	if i.number < 0 {
		return i.number + srcLength
	}

	return i.number
}

func (i *syntaxIndexSubscript) getRange(srcLength int) (start, step, count int) {
	start = i.getIndex(srcLength)
	if start >= 0 {
		return start, 0, 1
	}
	return 0, 0, 0
}
