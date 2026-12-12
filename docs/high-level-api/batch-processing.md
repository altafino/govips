# Batch processing

```go
results, err := img.Batch(files).
    Pipeline(avatar).
    Workers(4).
    Execute(ctx)
```

`Batch` returns a `BatchJob`. Go cannot give the constructor and the type the same name.

The pool size is `min(workers, GOMAXPROCS / libvipsConcurrency)`. libvips concurrency is process-wide and is left at whatever `vips.Startup` set. With the default govips config that value is 1, so the Go pool can use the machine. If you set libvips concurrency to `NumCPU`, pass `Workers(1)`.

`FailFast` stops scheduling after the first error. `BestEffort` is the default. `Execute` returns results in input order. `Stream` does the same unless `Unordered` is set. `Progress` runs after each file and may be called from a worker, one at a time.

`MemoryLimit` pauses a worker while `vips.ReadVipsMemStats` reports more than that many bytes, for up to five seconds. The reading includes the process-wide libvips cache, so it is a back-pressure hint, not a hard cap.

An empty file list succeeds with no results. If every file fails, `Execute` returns an error.
