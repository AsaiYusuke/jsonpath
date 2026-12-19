package syntax

import (
	"sort"
	"sync"
)

var sortSliceSyncPool = &sync.Pool{
	New: func() any { return new(sort.StringSlice) },
}

var nodeSliceSyncPool = &sync.Pool{
	New: func() any {
		slice := make([]any, 0, 10)
		return &slice
	},
}

func getSortedKeys(srcMap map[string]any) (*sort.StringSlice, int) {
	mapLength := len(srcMap)
	sortKeys := sortSliceSyncPool.Get().(*sort.StringSlice)
	if cap(*sortKeys) < mapLength {
		*sortKeys = make(sort.StringSlice, mapLength)
	}
	*sortKeys = (*sortKeys)[:mapLength]
	index := 0
	for key := range srcMap {
		(*sortKeys)[index] = key
		index++
	}
	sortKeysInPlace(sortKeys)
	return sortKeys, mapLength
}

func getKeys(srcMap map[string]any) (*sort.StringSlice, int) {
	mapLength := len(srcMap)
	keys := sortSliceSyncPool.Get().(*sort.StringSlice)
	if cap(*keys) < mapLength {
		*keys = make(sort.StringSlice, mapLength)
	}
	*keys = (*keys)[:mapLength]
	index := 0
	for key := range srcMap {
		(*keys)[index] = key
		index++
	}
	return keys, mapLength
}

func sortKeysInPlace(keys *sort.StringSlice) {
	if len(*keys) > 1 {
		sort.Sort(keys)
	}
}

func getSortedRecursiveKeys(srcMap map[string]any) (*sort.StringSlice, int) {
	mapLength := len(srcMap)
	sortKeys := sortSliceSyncPool.Get().(*sort.StringSlice)
	if cap(*sortKeys) < mapLength {
		*sortKeys = make(sort.StringSlice, mapLength)
	}
	*sortKeys = (*sortKeys)[:0]
	for key, value := range srcMap {
		switch value.(type) {
		case map[string]any, []any:
			*sortKeys = append(*sortKeys, key)
		}
	}
	keyLength := len(*sortKeys)
	if keyLength > 1 {
		sort.Sort(sortKeys)
	}
	return sortKeys, keyLength
}

func putSortSlice(sortKeys *sort.StringSlice) {
	if sortKeys != nil {
		sortSliceSyncPool.Put(sortKeys)
	}
}

func getNodeSlice() *[]any { return nodeSliceSyncPool.Get().(*[]any) }

func putNodeSlice(nodes *[]any) {
	*nodes = (*nodes)[:0]
	nodeSliceSyncPool.Put(nodes)
}

func ResetNodeSliceSyncPool() {
	nodeSliceSyncPool = &sync.Pool{
		New: func() any {
			slice := make([]any, 0, 10)
			return &slice
		},
	}
}
