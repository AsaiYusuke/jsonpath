package syntax

import (
	"container/list"
	"sync"
)

const (
	parseCacheMaxEntries    = 256
	parseCacheMaxQueryBytes = 4096
)

type parseCacheKey struct {
	jsonPath     string
	accessorMode bool
}

type parseCacheEntry struct {
	key parseCacheKey
	fn  func(src any, dst ...*[]any) ([]any, error)
}

type parseFuncCache struct {
	mutex   sync.Mutex
	entries map[parseCacheKey]*list.Element
	lru     list.List
}

var parseCache = parseFuncCache{
	entries: make(map[parseCacheKey]*list.Element),
}
