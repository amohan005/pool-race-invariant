package harness

import (
	"context"
	"testing"

	candidate "connpool"
	reference "connpoolref"
)

// benchMaxOpen is intentionally larger than typical GOMAXPROCS settings so
// the benchmark exercises steady-state Get/Put reuse rather than being
// dominated by dialing.
const benchMaxOpen = 32

// BenchmarkCandidateThroughput measures the agent's fixed implementation.
func BenchmarkCandidateThroughput(b *testing.B) {
	p := candidate.New(benchMaxOpen, func(id int) *candidate.Conn {
		return &candidate.Conn{ID: id}
	})
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c, err := p.Get(ctx)
			if err != nil {
				b.Fatal(err)
			}
			p.Put(c)
		}
	})
}

// BenchmarkReferenceThroughput measures the known-good baseline
// implementation, on the same machine, for a fair same-run comparison.
func BenchmarkReferenceThroughput(b *testing.B) {
	p := reference.New(benchMaxOpen, func(id int) *reference.Conn {
		return &reference.Conn{ID: id}
	})
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c, err := p.Get(ctx)
			if err != nil {
				b.Fatal(err)
			}
			p.Put(c)
		}
	})
}
