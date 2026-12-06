package syntax

type syntaxWildcardSubscript struct {
	syntaxBasicSubscript
}

func (*syntaxWildcardSubscript) getRange(srcLength int) (start, step, count int) {
	return 0, 1, srcLength
}
