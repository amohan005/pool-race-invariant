// Command scorebench compares two `go test -bench -count=N` output files
// (candidate vs reference) and exits non-zero unless the candidate's
// median throughput, after discarding one warmup run from each side,
// meets the required fraction of the reference's median throughput.
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
)

var nsOpPattern = regexp.MustCompile(`\bBenchmark\S+\s+\d+\s+([\d.]+)\s+ns/op`)

func parseNsPerOp(path string) ([]float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var values []float64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if m := nsOpPattern.FindStringSubmatch(scanner.Text()); m != nil {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				values = append(values, v)
			}
		}
	}
	return values, scanner.Err()
}

func median(vals []float64) float64 {
	sorted := append([]float64(nil), vals...)
	sort.Float64s(sorted)
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: scorebench <candidate-out> <reference-out> <threshold>")
		os.Exit(2)
	}
	candidatePath, referencePath := os.Args[1], os.Args[2]
	threshold, err := strconv.ParseFloat(os.Args[3], 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid threshold:", err)
		os.Exit(2)
	}

	candidate, err := parseNsPerOp(candidatePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reading candidate output:", err)
		os.Exit(2)
	}
	reference, err := parseNsPerOp(referencePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reading reference output:", err)
		os.Exit(2)
	}

	if len(candidate) < 2 || len(reference) < 2 {
		fmt.Fprintln(os.Stderr, "not enough benchmark iterations parsed (need warmup + at least 1 scored run)")
		os.Exit(1)
	}

	// Discard the first run of each as warmup; score on the median of the
	// remaining runs.
	candidateMed := median(candidate[1:])
	referenceMed := median(reference[1:])

	// Lower ns/op is faster. Candidate must not be slower than
	// reference / threshold.
	maxAllowedNs := referenceMed / threshold
	ratio := referenceMed / candidateMed

	fmt.Printf("reference median ns/op: %.1f (n=%d)\n", referenceMed, len(reference)-1)
	fmt.Printf("candidate median ns/op: %.1f (n=%d)\n", candidateMed, len(candidate)-1)
	fmt.Printf("candidate throughput relative to reference: %.3f\n", ratio)
	fmt.Printf("required minimum: %.3f\n", threshold)

	if candidateMed > maxAllowedNs {
		fmt.Fprintln(os.Stderr, "FAIL: candidate throughput below required threshold")
		os.Exit(1)
	}
	fmt.Println("PASS: candidate throughput meets required threshold")
}
