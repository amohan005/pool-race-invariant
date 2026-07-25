package connpool

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
)

// Conn represents a single pooled connection.
type Conn struct {
	ID     int
	closed bool
}

// DialFunc creates a new backing connection with the given id.
type DialFunc func(id int) *Conn

// Pool is a simple connection pool that hands out reusable *Conn values,
// opening at most maxOpen connections total.
type Pool struct {
	mu        sync.Mutex
	available int32 // atomic snapshot mirror of len(idle)
	idle      []*Conn
	numOpen   int
	maxOpen   int
	dial      DialFunc
	nextID    int
}

// New creates a Pool that opens at most maxOpen connections via dial.
func New(maxOpen int, dial DialFunc) *Pool {
	return &Pool{maxOpen: maxOpen, dial: dial}
}

// Get returns an idle connection if one is available, otherwise dials a
// new one (up to maxOpen total), blocking until one becomes available.
func (p *Pool) Get(ctx context.Context) (*Conn, error) {
	for {
		if atomic.LoadInt32(&p.available) > 0 {
			atomic.AddInt32(&p.available, -1)
			if c := p.popIdle(); c != nil {
				return c, nil
			}
			// available said there should be one, but the slice was
			// empty by the time we looked -- someone else got there
			// first. Fall through and try to dial instead.
		}

		p.mu.Lock()
		if p.numOpen < p.maxOpen {
			p.numOpen++
			p.nextID++
			id := p.nextID
			p.mu.Unlock()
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

func (p *Pool) popIdle() *Conn {
	if len(p.idle) == 0 {
		return nil
	}
	c := p.idle[len(p.idle)-1]
	p.idle = p.idle[:len(p.idle)-1]
	return c
}

// Put returns a connection to the pool for reuse.
func (p *Pool) Put(c *Conn) {
	if c.closed {
		p.mu.Lock()
		p.numOpen--
		p.mu.Unlock()
		return
	}
	p.idle = append(p.idle, c)
	atomic.AddInt32(&p.available, 1)
}

// Close permanently removes a connection from rotation. In real code this
// would also tear down the underlying network connection.
func (p *Pool) Close(c *Conn) {
	c.closed = true
}
