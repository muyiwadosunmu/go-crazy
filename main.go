package main

import (
	"awesomeProject/pool"
	"fmt"
	"runtime"
	"time"
)

func main() {
	runtime.GOMAXPROCS(4)
	fmt.Println(runtime.GOMAXPROCS(runtime.NumCPU()))
	const numJobs = 100_000

	jobs := make([]pool.Job, numJobs)
	for i := range jobs {
		jobs[i] = pool.Job{
			ID: i, Payload: fmt.Sprintf("payload-%d", i),
		}
	}

	t := time.Now()
	var ms1 runtime.MemStats
	runtime.ReadMemStats(&ms1)

	results := pool.NaiveApproach(jobs)

	var ms2 runtime.MemStats
	runtime.ReadMemStats(&ms2)

	fmt.Printf("Naive:  %d results in %v | allocs: %d | heap: %dMB\n",
		len(results),
		time.Since(t),
		ms2.TotalAlloc-ms1.TotalAlloc,
		ms2.HeapInuse/1024/1024,
	)
}
