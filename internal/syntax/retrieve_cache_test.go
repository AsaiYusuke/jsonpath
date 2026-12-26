package syntax

import (
	"container/list"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/AsaiYusuke/jsonpath/v2/config"
)

func resetParseCacheForTest() {
	parseCache.mutex.Lock()
	defer parseCache.mutex.Unlock()
	parseCache.entries = make(map[parseCacheKey]*list.Element)
	parseCache.lru.Init()
}

func TestParseCacheSeparatesAccessorMode(t *testing.T) {
	src := map[string]any{"a": float64(1)}

	values, err := Retrieve(`$.a`, src)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(values, []any{float64(1)}) {
		t.Fatalf("unexpected values: %#v", values)
	}

	cfg := config.Config{AccessorMode: true}
	accessors, err := Retrieve(`$.a`, src, cfg)
	if err != nil {
		t.Fatal(err)
	}
	accessor, ok := accessors[0].(config.Accessor)
	if !ok {
		t.Fatalf("expected accessor, got %T", accessors[0])
	}
	if got := accessor.Get(); got != float64(1) {
		t.Fatalf("unexpected accessor value: %#v", got)
	}

	values, err = Retrieve(`$.a`, src)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(values, []any{float64(1)}) {
		t.Fatalf("unexpected values after accessor retrieval: %#v", values)
	}
}

func TestParseCacheBypassesCustomFunctions(t *testing.T) {
	src := []any{float64(2)}
	multiplyBy := func(multiplier float64) func(any) (any, error) {
		return func(value any) (any, error) {
			return value.(float64) * multiplier, nil
		}
	}
	firstConfig := config.Config{}
	firstConfig.SetFilterFunction("twice", multiplyBy(2))
	secondConfig := config.Config{}
	secondConfig.SetFilterFunction("twice", multiplyBy(3))

	for _, test := range []struct {
		config config.Config
		want   []any
	}{
		{config: firstConfig, want: []any{float64(4)}},
		{config: secondConfig, want: []any{float64(6)}},
	} {
		got, err := Retrieve(`$[*].twice()`, src, test.config)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Fatalf("got %#v, want %#v", got, test.want)
		}
	}
}

func TestParseCacheIsBounded(t *testing.T) {
	for i := range parseCacheMaxEntries + 1 {
		if _, err := Parse(fmt.Sprintf(`$.field%d`, i)); err != nil {
			t.Fatalf("unexpected parse error for query %d: %v", i, err)
		}
	}

	parseCache.mutex.Lock()
	defer parseCache.mutex.Unlock()
	if got := parseCache.lru.Len(); got > parseCacheMaxEntries {
		t.Fatalf("cache has %d entries, maximum is %d", got, parseCacheMaxEntries)
	}
}

func TestParseCacheConcurrentReuse(t *testing.T) {
	const goroutines = 16
	const iterations = 20

	var wait sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := range goroutines {
		wait.Add(1)
		go func(value float64) {
			defer wait.Done()
			for range iterations {
				got, err := Retrieve(`$.a`, map[string]any{"a": value})
				if err != nil {
					errs <- err
					return
				}
				if !reflect.DeepEqual(got, []any{value}) {
					errs <- fmt.Errorf("got %#v, want %#v", got, []any{value})
					return
				}
			}
		}(float64(i))
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestParseCacheConcurrentErrors(t *testing.T) {
	fn, err := Parse(`$.missing`)
	if err != nil {
		t.Fatal(err)
	}

	const goroutines = 16
	var wait sync.WaitGroup
	errs := make(chan error, goroutines)
	for range goroutines {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if _, err := fn(map[string]any{}); err == nil {
				errs <- fmt.Errorf("expected a missing-field error")
			}
		}()
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestParseCachesDirectCalls(t *testing.T) {
	const firstQuery = `$.parse_cache_direct_first`
	const secondQuery = `$.parse_cache_direct_second`

	first, err := Parse(firstQuery)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(secondQuery); err != nil {
		t.Fatal(err)
	}

	if _, err := Parse(firstQuery); err != nil {
		t.Fatal(err)
	}

	parseCache.mutex.Lock()
	defer parseCache.mutex.Unlock()
	firstElement, ok := parseCache.entries[parseCacheKey{jsonPath: firstQuery}]
	if !ok {
		t.Fatalf("direct Parse call did not populate the cache for %q", firstQuery)
	}
	if got := parseCache.lru.Front(); got != firstElement {
		t.Fatalf("cached Parse call did not refresh the LRU entry for %q", firstQuery)
	}

	values, err := first(map[string]any{"parse_cache_direct_first": float64(1)})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(values, []any{float64(1)}) {
		t.Fatalf("unexpected values from cached parser: %#v", values)
	}
}

func TestParseCacheBypassesAggregateFunctions(t *testing.T) {
	resetParseCacheForTest()
	src := []any{float64(1), float64(2)}

	cfg := config.Config{}
	cfg.SetAggregateFunction("sum", func(values []any) (any, error) {
		total := float64(0)
		for _, value := range values {
			total += value.(float64)
		}
		return total, nil
	})

	got, err := Retrieve(`$.*.sum()`, src, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []any{float64(3)}) {
		t.Fatalf("got %#v, want aggregate result", got)
	}

	parseCache.mutex.Lock()
	defer parseCache.mutex.Unlock()
	key := parseCacheKey{jsonPath: `$.*.sum()`, accessorMode: false}
	if _, ok := parseCache.entries[key]; ok {
		t.Fatal("custom aggregate query was cached")
	}
}

func TestParseCacheBypassesLongQueries(t *testing.T) {
	resetParseCacheForTest()
	query := "$." + strings.Repeat("x", parseCacheMaxQueryBytes)

	parseCache.mutex.Lock()
	before := parseCache.lru.Len()
	parseCache.mutex.Unlock()

	if _, err := Parse(query); err != nil {
		t.Fatalf("unexpected parse error for over-limit query: %v", err)
	}

	parseCache.mutex.Lock()
	defer parseCache.mutex.Unlock()
	if got := parseCache.lru.Len(); got != before {
		t.Fatalf("long query changed cache size: got %d, want %d", got, before)
	}
	key := parseCacheKey{jsonPath: query}
	if _, ok := parseCache.entries[key]; ok {
		t.Fatal("over-limit query was cached")
	}
}

func TestParseErrorsAreNotCached(t *testing.T) {
	resetParseCacheForTest()
	const query = `$[`

	if _, err := Parse(query); err == nil {
		t.Fatal("expected invalid JSONPath to fail")
	}

	parseCache.mutex.Lock()
	defer parseCache.mutex.Unlock()
	key := parseCacheKey{jsonPath: query}
	if _, ok := parseCache.entries[key]; ok {
		t.Fatal("parse error was cached")
	}
	if got := parseCache.lru.Len(); got != 0 {
		t.Fatalf("parse error changed cache size: got %d", got)
	}
}

func TestParseCacheEvictsLeastRecentlyUsedEntry(t *testing.T) {
	resetParseCacheForTest()

	queries := make([]string, parseCacheMaxEntries+1)
	for i := range queries {
		queries[i] = fmt.Sprintf(`$.eviction_field_%d`, i)
		if _, err := Parse(queries[i]); err != nil {
			t.Fatalf("unexpected parse error for query %d: %v", i, err)
		}
	}

	parseCache.mutex.Lock()
	defer parseCache.mutex.Unlock()
	if got := parseCache.lru.Len(); got != parseCacheMaxEntries {
		t.Fatalf("got %d cache entries, want %d", got, parseCacheMaxEntries)
	}
	if _, ok := parseCache.entries[parseCacheKey{jsonPath: queries[0]}]; ok {
		t.Fatal("least recently used entry was not evicted")
	}
	if _, ok := parseCache.entries[parseCacheKey{jsonPath: queries[parseCacheMaxEntries]}]; !ok {
		t.Fatal("newest entry was not retained")
	}
}

func TestCachedParserReusesCallerBuffer(t *testing.T) {
	resetParseCacheForTest()
	const query = `$.cached_buffer`
	src := map[string]any{"cached_buffer": float64(7)}

	fn, err := Parse(query)
	if err != nil {
		t.Fatal(err)
	}
	dst := []any{float64(-1), float64(-2)}
	for range 2 {
		got, err := fn(src, &dst)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, []any{float64(7)}) {
			t.Fatalf("got %#v, want cached result", got)
		}
		if len(dst) != 1 || dst[0] != float64(7) {
			t.Fatalf("destination buffer was not reused: %#v", dst)
		}
	}
}
