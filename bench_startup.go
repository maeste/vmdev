//go:build bench

package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

// BenchmarkResults holds benchmark results for analysis
type BenchmarkResults struct {
	iterations int
	totalTime  time.Duration
	minTime    time.Duration
	maxTime    time.Duration
	avgTime    time.Duration
	times      []time.Duration
}

// String returns a formatted string of the results
func (r *BenchmarkResults) String() string {
	return fmt.Sprintf("=== CLI Startup Benchmark Results ===\n"+
		"Iterations: %d\n"+
		"Average: %v\n"+
		"Min: %v\n"+
		"Max: %v\n",
		r.iterations, r.avgTime, r.minTime, r.maxTime)
}

// runBenchmark runs a benchmark for the given command
func runBenchmark(cmd string, args []string, iterations int) *BenchmarkResults {
	// Warm up - run 3 times to warm caches
	for i := 0; i < 3; i++ {
		exec.Command(cmd, args...).Run()
	}

	var totalTime time.Duration
	minTime := time.Hour
	maxTime := time.Duration(0)
	times := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		c := exec.Command(cmd, args...)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		c.Run()
		elapsed := time.Since(start)
		times[i] = elapsed
		totalTime += elapsed
		if elapsed < minTime {
			minTime = elapsed
		}
		if elapsed > maxTime {
			maxTime = elapsed
		}
	}

	return &BenchmarkResults{
		iterations: iterations,
		totalTime:  totalTime,
		minTime:    minTime,
		maxTime:    maxTime,
		avgTime:    totalTime / time.Duration(iterations),
		times:      times,
	}
}

func main() {
	iterations := 10

	fmt.Println("=== CLI Performance Benchmark Suite ===")
	fmt.Println()

	// Benchmark --version
	fmt.Println("Benchmarking: vmdev --version")
	results := runBenchmark("./vmdev", []string{"--version"}, iterations)
	fmt.Printf("%s\n", results.String())

	// Benchmark --help
	fmt.Println("Benchmarking: vmdev --help")
	results = runBenchmark("./vmdev", []string{"--help"}, iterations)
	fmt.Printf("%s\n", results.String())

	// Benchmark list command (cold)
	fmt.Println("Benchmarking: vmdev list (cold start)")
	results = runBenchmark("./vmdev", []string{"list"}, iterations)
	fmt.Printf("%s\n", results.String())

	// Check binary size
	fmt.Println("Binary size check:")
	if data, err := os.Stat("./vmdev"); err == nil {
		sizeMB := float64(data.Size()) / (1024 * 1024)
		fmt.Printf("  Size: %.2f MB\n", sizeMB)
		if sizeMB < 15 {
			fmt.Println("  Status: PASS (<15MB target)")
		} else {
			fmt.Println("  Status: FAIL (>=15MB target)")
		}
	}

	fmt.Println()
	fmt.Println("=== Targets ===")
	fmt.Println("Startup time: <100ms for help/list")
	fmt.Println("Binary size: <15MB")
	fmt.Println("Memory usage: <50MB")
}
