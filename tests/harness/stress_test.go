package harness

import (
	"context"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pool "connpool"
)

func envInt(name string, def int) int {
	if v := os.Getenv(name); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// TestStress hammers a pool with many concurrent Get/Put/Close callers.
//
// The primary detector for the underlying bug is the -race flag, which
// tests/test.sh always passes when invoking this test. The two checks
// below are a behavioral backstop, expressed purely through connpool's
// public API, in case corruption happens not to trip the dynamic race
// instrumentation on a particular run:
//
//  1. No connection ID is ever held by two callers at the same time.
//  2. The pool never dials more distinct connections than maxOpen allows.
//
// Goroutine count and GOMAXPROCS are varied across repeated invocations by
// test.sh (not by this file) to widen the set of interleavings exercised,
// since a single run is not guaranteed to trip every race.
func TestStress(t *testing.T) {
	goroutines := envInt("STRESS_GOROUTINES", 50)
	const maxOpen = 16
	const totalOps = 20000
	opsPerGoroutine := totalOps / goroutines
	if opsPerGoroutine < 1 {
		opsPerGoroutine = 1
	}

	var dialCount int32
	p := pool.New(maxOpen, func(id int) *pool.Conn {
		atomic.AddInt32(&dialCount, 1)
		return &pool.Conn{ID: id}
	})

	var mu sync.Mutex
	heldBy := make(map[int]int) // conn ID -> current holder count

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var dupDetected int32
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(idx int) {
			defer wg.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				c, err := p.Get(ctx)
				if err != nil {
					return // context deadline; stop this goroutine
				}

				mu.Lock()
				heldBy[c.ID]++
				if heldBy[c.ID] > 1 {
					atomic.StoreInt32(&dupDetected, 1)
				}
				mu.Unlock()

				// A small amount of simulated work widens the window in
				// which a genuine double hand-out would be observed by
				// the check above.
				runtime.Gosched()

				mu.Lock()
				heldBy[c.ID]--
				mu.Unlock()

				if (idx+i)%97 == 0 {
					p.Close(c)
				} else {
					p.Put(c)
				}
			}
		}(g)
	}
	wg.Wait()

	if atomic.LoadInt32(&dupDetected) != 0 {
		t.Fatalf("invariant violated: a connection was held by two callers at the same time")
	}
	if got := int(atomic.LoadInt32(&dialCount)); got > maxOpen {
		t.Fatalf("invariant violated: pool dialed %d connections, exceeding maxOpen=%d", got, maxOpen)
	}
}
