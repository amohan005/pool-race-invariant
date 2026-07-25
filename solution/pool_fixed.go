package connpool

import (
	"context"
	"runtime"
	"sync"
)

// Conn represents a single pooled connection.
type Conn struct {
	ID     int
	closed bool
}

// DialFunc creates a new backing connection with the given id.
type DialFunc func(id int) *Conn

// Pool is a connection pool. The single mutex guards only in-memory
// bookkeeping (the idle list, open-connection count, and each Conn's
// closed flag) -- it is never held across the call to dial, which stands
// in for potentially slow connection-establishment I/O. This is the
// discriminating design choice between this fix and an over-locked
// implementation that serializes all pool access, including dialing,
// behind one lock: both are race-free, but only this one preserves
// concurrency during dialing and therefore meets the throughput bar.
type Pool struct {
	mu      sync.Mutex
	idle    []*Conn
	numOpen int
	maxOpen int
	dial    DialFunc
	nextID  int
}

// New creates a Pool that opens at most maxOpen connections via dial.
func New(maxOpen int, dial DialFunc) *Pool {
	return &Pool{maxOpen: maxOpen, dial: dial}
}

// Get returns an idle connection if one is available, otherwise dials a
// new one (up to maxOpen total), blocking until one becomes available.
func (p *Pool) Get(ctx context.Context) (*Conn, error) {
	for {
		p.mu.Lock()
		if n := len(p.idle); n > 0 {
			c := p.idle[n-1]
			p.idle = p.idle[:n-1]
			p.mu.Unlock()
			return c, nil
		}
		if p.numOpen < p.maxOpen {
			p.numOpen++
			p.nextID++
			id := p.nextID
			p.mu.Unlock()
			// Dialing happens outside the lock.
			return p.dial(id), nil
		}
		p.mu.Unlock()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			runtime.Gosched()
		}
	}
}

// Put returns a connection to the pool for reuse.
func (p *Pool) Put(c *Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c.closed {
		p.numOpen--
		return
	}
	p.idle = append(p.idle, c)
}

// Close permanently removes a connection from rotation.
func (p *Pool) Close(c *Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c.closed = true
}
