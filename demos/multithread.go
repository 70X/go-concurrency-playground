package demos

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

// Heavy pure-CPU work. Return a value so the compiler can't elide it.
func heavy(iters int) uint64 {
	var s uint64
	for i := range iters {
		// cheap arithmetic that still burns ALU cycles and touches memory a bit
		s += uint64(i%9973 + 1)
	}
	return s
}

func runFixed(workers, procs, iters int) time.Duration {
	runtime.GOMAXPROCS(procs)

	debug.SetGCPercent(-1)
	_ = heavy(1_000_000) // warm up caches/branch predictor

	var wg sync.WaitGroup
	results := make([]uint64, workers)

	start := time.Now()
	for w := range workers {
		id := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[id] = heavy(iters)
		}()
	}
	wg.Wait()
	runtime.KeepAlive(results) // make sure results are considered "used"
	return time.Since(start)
}

func plotRuntimes(workers []int, durations []time.Duration) {
	fmt.Println("\nASCII Plot (runtime vs workers)")
	max := durations[0].Seconds()
	for _, d := range durations {
		if d.Seconds() > max {
			max = d.Seconds()
		}
	}

	for i, w := range workers {
		barLen := int((durations[i].Seconds() / max) * 50) // scale to 50 chars
		fmt.Printf("%2d workers | %6.2fs | %s\n", w, durations[i].Seconds(), string(repeat('#', barLen)))
	}
}

func repeat(char rune, count int) string {
	bar := make([]rune, count)
	for i := range bar {
		bar[i] = char
	}
	return string(bar)
}

func RunMultiThread() {
	cpus := runtime.NumCPU()
	fmt.Printf("CPU cores: %d\n\n", cpus)

	iters := 500_000_000
	maxWorkers := 20

	fmt.Printf("Workers | Concurrent | Parallel \n")
	fmt.Println("------------------------------------------------------")

	tConcurrent := make([]time.Duration, 0)
	tParallel := make([]time.Duration, 0)
	workers := make([]int, 0)
	for w := 1; w <= maxWorkers; w++ {
		t1 := runFixed(w, 1, iters)
		tAll := runFixed(w, cpus, iters)

		fmt.Printf("%7d | %15v | %17v\n", w, t1, tAll)
		workers = append(workers, w)
		tConcurrent = append(tConcurrent, t1)
		tParallel = append(tParallel, tAll)
	}
	plotRuntimes(workers, tConcurrent)
	plotRuntimes(workers, tParallel)
}
