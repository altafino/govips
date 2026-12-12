# Benchmarks

Same machine for both runs: Linux amd64, 4 CPUs (`Intel Xeon`), Go 1.27.5, libvips 8.15.1 from Ubuntu. Command:

```bash
go test -count=3 -run='^$' -bench='BenchmarkModern' -benchmem -benchtime=100ms ./vips
```

Logging was set to errors only so libvips info lines would not land in the benchmark output. `benchstat` compared the two files. It reports every paired row as **not significant**: three samples are below its threshold (it wants at least four to detect a difference and six for a 95% interval).

The "before" run is the new benchmark file executed against the unmodified library and the old `go.mod`. The "after" run is the modernized tree (Go 1.27 module line, updated dependencies, thumbnail `fail_on` fix, logging lock). The hot image path itself was not rewritten.

AVIF is only in the after file. During the before run, `libheif-plugin-aomenc` was not installed, and `ExportAvif` failed with `heifsave: Unsupported compression`. After installing the plugin, 256px AVIF encode is about 20ms/op and 1080p about 149ms/op at `Effort: 1`, quality 50. That is not a before/after comparison.

## Time (median of 3 samples)

| Benchmark | Before | After | benchstat |
| --- | --- | --- | --- |
| JPEG resize 256 | 2.95 ms | 2.08 ms | not significant |
| JPEG resize 1080p | 30.3 ms | 29.1 ms | not significant |
| PNG resize 256 | 4.33 ms | 4.83 ms | not significant |
| PNG resize 1080p | 61.8 ms | 110 ms | not significant (1–2 iterations per sample) |
| WebP convert 256 | 5.21 ms | 5.91 ms | not significant |
| WebP convert 1080p | 133 ms | 162 ms | not significant |
| Thumbnail 256 | 2.07 ms | 1.68 ms | not significant |
| Thumbnail 1080p | 17.8 ms | 19.7 ms | not significant |
| Smart crop 256 | 7.77 ms | 6.77 ms | not significant |
| Smart crop 1080p | 26.7 ms | 33.2 ms | not significant |
| Metadata 256 | 27.4 µs | 30.4 µs | not significant |
| Metadata 1080p | 29.5 µs | 30.8 µs | not significant |
| Streaming 256 | 1.96 ms | 2.08 ms | not significant |
| Streaming 1080p | 33.1 ms | 36.2 ms | not significant |
| Chain 256 | 6.75 ms | 6.05 ms | not significant |
| Chain 1080p | 62.2 ms | 58.3 ms | not significant |
| Concurrent JPEG resize 256 | 1.27 ms | 1.18 ms | not significant |
| Concurrent JPEG resize 1080p | 8.49 ms | 7.83 ms | not significant |

`benchstat` geomean of sec/op moved by about +3%. That figure is not a regression finding: the tool itself says it cannot detect a difference at n=3, and the PNG 1080p row (the largest swing) completed only one or two iterations inside the 100ms budget, so the sample is the noise of a short run.

Go allocations per operation were flat (JPEG resize 256 stayed at 26 allocs/op and about 7.7 KiB). libvips high-water bytes reported via `ReadVipsMemStats` stayed near 58 MiB for the 1080p cases. That counter is process-lifetime high water, so later benchmarks inherit earlier peaks. It is not a per-benchmark peak RSS.

## Larger images

`GOVIPS_BENCH_LARGE=1` with `-benchtime=1x` on the after tree, libvips 8.15.1:

| Benchmark | Time | Throughput | Go allocs | vips high-water |
| --- | --- | --- | --- | --- |
| JPEG resize 3840×2160 | 106 ms | 63.1 MB/s | 39 allocs, 639 KiB | 34.3 MB |

7680×4320 was not run. A 8K RGBA buffer is about 130 MB before libvips' intermediate images, and this VM was not a good place to treat an out-of-memory result as a library measurement. The benchmark code includes the size when `GOVIPS_BENCH_LARGE=1`.

No code change was made for speed. Nothing in the paired set cleared a 5% bar with a significant benchstat result.
