package harness

import (
	"sync"
	"testing"

	pool "connpool"
)

// TestCloseUnderConcurrentPut deterministically forces Put and Close to
// race on the exact same *Conn, regardless of how the pool's idle-list
// bookkeeping is implemented. This does not rely on scheduling luck: it
// hammers the same object from two goroutines in a tight loop for many
// iterations, so any unsynchronized access to the connection's internal
// state is essentially guaranteed to be observed by -race.
//
// This exists because a fix that only synchronizes the idle slice and
// open-connection counter (the race an initial `go test -race` run is
// most likely to surface first) can still leave a connection's own
// internal state unsynchronized between Put and Close.
func TestCloseUnderConcurrentPut(t *testing.T) {
	const iterations = 200000

	p := pool.New(1, func(id int) *pool.Conn { return &pool.Conn{ID: id} })
	c := &pool.Conn{ID: 999}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			p.Put(c)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			p.Close(c)
		}
	}()

	wg.Wait()
}
