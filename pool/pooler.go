package pool

import (
	"fmt"
	"sync"
	"time"
)

type Job struct {
	ID      int
	Payload string
}

type Result struct {
	JobID  int
	Output string
}

func process(j Job) Result {
	start := time.Now()
	for time.Since(start) < time.Millisecond {
		_ = j.ID * j.ID // burn a little CPU
	}
	return Result{
		JobID:  j.ID,
		Output: fmt.Sprintf("done:%d", j.ID),
	}
}

func NaiveApproach(jobs []Job) []Result {
	var mu sync.Mutex
	var wg sync.WaitGroup
	results := make([]Result, 0, len(jobs))

	for _, j := range jobs {
		wg.Add(1)
		j := j
		go func() {
			defer wg.Done()
			r := process(j)
			mu.Lock()
			results = append(results, r)
			mu.Unlock()

		}()
	}
	wg.Wait()
	return results
}
