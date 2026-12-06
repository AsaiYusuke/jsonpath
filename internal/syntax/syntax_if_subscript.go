package syntax

type syntaxSubscript interface {
	isValueGroup() bool
	getRange(srcLength int) (start, step, count int)
}
