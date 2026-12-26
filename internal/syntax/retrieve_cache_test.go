package syntax

import (
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/AsaiYusuke/jsonpath/v2/config"
)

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
