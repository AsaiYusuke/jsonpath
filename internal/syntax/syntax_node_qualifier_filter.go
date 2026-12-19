package syntax

import (
	"github.com/AsaiYusuke/jsonpath/v2/errors"
)

type syntaxFilterQualifier struct {
	*syntaxBasicNode

	query syntaxQuery
}

func (f *syntaxFilterQualifier) retrieve(
	root, current any, results *[]any) errors.ErrorRuntime {

	switch typedNodes := current.(type) {
	case map[string]any:
		return f.retrieveMap(root, typedNodes, results)

	case []any:
		return f.retrieveList(root, typedNodes, results)

	default:
		return f.newErrTypeUnmatched(msgTypeObjectOrArray, current)
	}
}

func (f *syntaxFilterQualifier) retrieveMap(
	root any, srcMap map[string]any, results *[]any) errors.ErrorRuntime {

	if len(srcMap) == 0 {
		return f.newErrMemberNotExist()
	}

	keys, keyLength := getKeys(srcMap)

	buf := getNodeSlice()
	if cap(*buf) < keyLength {
		*buf = make([]any, keyLength)
	}
	*buf = (*buf)[:keyLength]
	for index := range *keys {
		(*buf)[index] = srcMap[(*keys)[index]]
	}

	scratch := getSyntaxQueryScratch()
	defer putSyntaxQueryScratch(scratch)
	valueList := f.query.compute(root, *buf, scratch)

	putNodeSlice(buf)

	var deepestError errors.ErrorRuntime
	matchedKeyLength := keyLength

	if len(valueList) != len(srcMap) {
		if valueList[0] == emptyEntity {
			putSortSlice(keys)
			return f.newErrMemberNotExist()
		}
	} else {
		matchedKeyLength = 0
		for index := range keyLength {
			if valueList[index] == emptyEntity {
				continue
			}
			(*keys)[matchedKeyLength] = (*keys)[index]
			matchedKeyLength++
		}
		if matchedKeyLength < keyLength {
			*keys = (*keys)[:matchedKeyLength]
		}
	}

	sortKeysInPlace(keys)

	for index := range matchedKeyLength {
		if err := f.retrieveMapNext(root, srcMap, (*keys)[index], results); len(*results) == 0 && err != nil {
			deepestError = f.getMostResolvedError(err, deepestError)
		}
	}

	putSortSlice(keys)

	if len(*results) > 0 {
		return nil
	}

	if deepestError == nil {
		return f.newErrMemberNotExist()
	}

	return deepestError
}

func (f *syntaxFilterQualifier) retrieveList(
	root any, srcList []any, results *[]any) errors.ErrorRuntime {

	if len(srcList) == 0 {
		return f.newErrMemberNotExist()
	}

	scratch := getSyntaxQueryScratch()
	defer putSyntaxQueryScratch(scratch)
	valueList := f.query.compute(root, srcList, scratch)

	isEachResult := len(valueList) == len(srcList)

	if !isEachResult {
		if valueList[0] == emptyEntity {
			return f.newErrMemberNotExist()
		}
	}

	var deepestError errors.ErrorRuntime

	for index := range srcList {
		if isEachResult {
			if valueList[index] == emptyEntity {
				continue
			}
		}
		if err := f.retrieveListNext(root, srcList, index, results); len(*results) == 0 && err != nil {
			deepestError = f.getMostResolvedError(err, deepestError)
		}
	}

	if len(*results) > 0 {
		return nil
	}

	if deepestError == nil {
		return f.newErrMemberNotExist()
	}

	return deepestError
}
