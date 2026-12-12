package img

import (
	"context"
	"sync"
	"time"
)

// BatchJob runs one pipeline over many files.
// Batch is the constructor. The type has a different name because Go
// cannot give a function and a type the same identifier.
type BatchJob struct {
	files     []string
	pipe      Pipeline
	workers   int
	failFast  bool
	ordered   bool
	progress  func(done, total int)
	memoryMax int64
}

// BatchResult is one file in a batch.
type BatchResult struct {
	Path  string
	Bytes []byte
	Stats Stats
	Err   error
}

// Batch starts a batch over local files. The default is one worker and ordered results.
func Batch(files []string) BatchJob {
	return BatchJob{files: append([]string(nil), files...), workers: 1, ordered: true, pipe: NewPipeline()}
}

// Pipeline sets the reusable pipeline applied to every file.
func (b BatchJob) Pipeline(p Pipeline) BatchJob {
	b.pipe = p
	return b
}

// Workers caps the pool. The effective size is also limited by
// GOMAXPROCS / libvips concurrency so the process does not oversubscribe.
func (b BatchJob) Workers(n int) BatchJob {
	b.workers = n
	return b
}

// FailFast stops scheduling more files after the first error.
func (b BatchJob) FailFast() BatchJob {
	b.failFast = true
	return b
}

// BestEffort keeps going after individual file errors.
func (b BatchJob) BestEffort() BatchJob {
	b.failFast = false
	return b
}

// Unordered delivers Stream results as they finish. Execute still returns
// a slice aligned with the input order.
func (b BatchJob) Unordered() BatchJob {
	b.ordered = false
	return b
}

// Progress is called after each file with the number of finished files.
// Calls are serialized.
func (b BatchJob) Progress(fn func(done, total int)) BatchJob {
	b.progress = fn
	return b
}

// MemoryLimit pauses a worker while libvips reports more than n bytes.
// The check is best-effort.
func (b BatchJob) MemoryLimit(n int64) BatchJob {
	b.memoryMax = n
	return b
}

// Execute runs the batch and returns one result per input file, in input order.
func (b BatchJob) Execute(ctx context.Context) ([]BatchResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if b.workers < 1 {
		return nil, wrap("batch", ErrInvalidPipeline, errString("workers must be >= 1"))
	}
	results := make([]BatchResult, len(b.files))
	err := b.drive(ctx, func(i int, res BatchResult) error {
		results[i] = res
		return nil
	})
	if err != nil {
		return results, err
	}
	allFailed := len(results) > 0
	for _, res := range results {
		if res.Err == nil {
			allFailed = false
			break
		}
	}
	if allFailed {
		return results, wrap("batch", ErrDecodeFailed, results[0].Err)
	}
	return results, nil
}

// Stream calls fn for each finished file. When Ordered is set, fn sees files
// in input order and may block until the next index is ready.
func (b BatchJob) Stream(ctx context.Context, fn func(BatchResult) error) error {
	if fn == nil {
		return wrap("batch", ErrInvalidInput, errString("nil stream function"))
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if !b.ordered {
		return b.drive(ctx, func(_ int, res BatchResult) error { return fn(res) })
	}
	ready := make([]BatchResult, len(b.files))
	seen := make([]bool, len(b.files))
	var mu sync.Mutex
	next := 0
	var streamErr error
	err := b.drive(ctx, func(i int, res BatchResult) error {
		mu.Lock()
		defer mu.Unlock()
		if streamErr != nil {
			return streamErr
		}
		ready[i] = res
		seen[i] = true
		for next < len(seen) && seen[next] {
			if err := fn(ready[next]); err != nil {
				streamErr = err
				return err
			}
			next++
		}
		return nil
	})
	if streamErr != nil {
		return streamErr
	}
	return err
}

func (b BatchJob) drive(ctx context.Context, emit func(int, BatchResult) error) error {
	if len(b.files) == 0 {
		return nil
	}
	workers := capWorkers(b.workers)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	done := 0
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if b.failFast {
					mu.Lock()
					stopped := first != nil
					mu.Unlock()
					if stopped {
						continue
					}
				}
				if err := waitMemory(ctx, b.memoryMax); err != nil {
					res := BatchResult{Path: b.files[i], Err: wrap("batch", ErrResourceLimit, err)}
					_ = emit(i, res)
					continue
				}
				im := b.pipe.FromFile(b.files[i]).WithContext(ctx)
				buf, stats, err := im.BytesWithStats()
				res := BatchResult{Path: b.files[i], Bytes: buf, Stats: stats, Err: err}
				if err := emit(i, res); err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
					cancel()
					continue
				}
				if err != nil && b.failFast {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
					cancel()
				}
				if b.progress != nil {
					mu.Lock()
					done++
					n := done
					mu.Unlock()
					b.progress(n, len(b.files))
				}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for i := range b.files {
			select {
			case <-ctx.Done():
				return
			case jobs <- i:
			}
		}
	}()
	wg.Wait()
	return first
}

func waitMemory(ctx context.Context, max int64) error {
	if max <= 0 {
		return nil
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		var stats memStats
		readMem(&stats)
		if stats.mem <= max {
			return nil
		}
		if time.Now().After(deadline) {
			return errString("memory limit is still exceeded")
		}
		timer := time.NewTimer(20 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
