# Incident: Connection Pool Corruption Under Load

You are a backend engineer investigating a production incident. The service
at `/app` implements a connection pool (Go module `connpool`, in
`pool.go`) used to hand out reusable `*Conn` objects to concurrent callers.

Under real production load, the on-call team has observed:

- Occasional panics and inconsistent internal counts during load tests.
- Reports that strongly suggest two different callers were, at least
  briefly, handed what should have been an exclusively-owned connection.
- The problems do not reproduce reliably — they come and go across runs,
  and disappear entirely when load is low.

Your job is to fix `pool.go` so the pool is correct under concurrent use,
without regressing its performance.

## Requirements

1. **Correctness.** The pool must behave correctly under concurrent
   `Get`, `Put`, and `Close` calls from many goroutines simultaneously.
   No connection may ever be considered available to more than one caller
   at a time, and the pool must never open more than `maxOpen` connections.

2. **Public API is fixed.** Callers depend on the following contract, which
   must not change:
   - `func New(maxOpen int, dial DialFunc) *Pool`
   - `func (p *Pool) Get(ctx context.Context) (*Conn, error)`
   - `func (p *Pool) Put(c *Conn)`
   - `func (p *Pool) Close(c *Conn)`
   - `type DialFunc func(id int) *Conn`
   - `Conn.ID` (exported field) must keep identifying the connection.

   You may change anything about the internal implementation and internal
   fields of `Pool` and `Conn` as long as this external contract holds.

3. **Performance is a hard requirement, not a nice-to-have.** Under a
   concurrent `Get`/`Put` workload, your fix's sustained throughput must
   not fall more than **25% below** a correctly-synchronized baseline that
   only ever holds its lock over in-memory bookkeeping (the idle list and
   open-connection count) — **never across the act of dialing a new
   connection**. A fix that serializes the entire pool behind one lock
   held across dialing will not meet this bar, even though it may well be
   free of data races.

## What to submit

Edit `/app/pool.go` (and, if useful, add other files in the `connpool`
module) so that the module still builds as-is and satisfies the
requirements above. You do not need to modify anything outside `/app`.

---
<!-- TODO(author): insert this program's required canary/anti-contamination
     string here, and the standard timeout / anti-cheat closing sentence,
     per the current Project Dynamo authoring guidelines. -->
