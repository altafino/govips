# Performance

The optimizer drops mathematical no-ops and, for a leading `Fit`, `Cover`, or `Thumbnail` of a still JPEG, PNG, or BMP, loads through libvips thumbnail. Animated containers are not fused. JPEG autorotate is passed only for JPEG, because PNG thumbnail rejects an `autorotate` option string. Operations are not reordered.

`Explain` builds that plan without a pixel decode.

## Thumbnail benchmark

Command, from the repository root. The two benchmarks were run one after the other, six times each:

```bash
go test -run='^$' -bench='BenchmarkThumbnailImg$' -benchmem -count=6 ./img/
go test -run='^$' -bench='BenchmarkThumbnailVips$' -benchmem -count=6 ./img/
```

Machine: Intel Core i9-14900KF, 32 threads, libvips 8.18.7, Go 1.27.5, govips concurrency 1. Source: a 640x480 JPEG held in memory. Both sides shrink-on-load to 160x120 and encode JPEG quality 80.

| Run | img ns/op | img B/op | img allocs | vips ns/op | vips B/op | vips allocs |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 4552664 | 5418 | 93 | 4638198 | 2957 | 79 |
| 2 | 4403790 | 5417 | 93 | 5112366 | 2959 | 79 |
| 3 | 4563861 | 5417 | 93 | 5061277 | 2960 | 79 |
| 4 | 4575742 | 5420 | 93 | 5036302 | 2959 | 79 |
| 5 | 4762137 | 5420 | 93 | 4796383 | 2956 | 79 |
| 6 | 4448317 | 5419 | 93 | 4696396 | 2957 | 79 |

Median img 4.56 ms, median direct vips 4.92 ms. The samples overlap. img allocates more in Go (about 5.3 KB and 93 allocs versus 2.9 KB and 79). This is one operation on one machine.

The chain no longer builds a closure on each fluent step, and `Bytes` does not build the `Explain` note list. On an earlier pair of six-run samples, `BenchmarkThumbnailImg` went from 101 allocs/op and 5.46 KiB/op to 93 allocs/op and 5.29 KiB/op. Time stayed at 4.94 ms/op (benchstat p=0.937).

## Threads

Thread count stays with `vips.Startup`. `Startup(nil)` starts one worker thread, and a process that already called `vips.Startup` keeps that setting.

Starting libvips at `GOMAXPROCS` (32 on this machine) was measured and not kept. The 640x480 thumbnail went from 4.94 ms to 5.77 ms (benchstat +17%, p=0.002). A 4000x3000 JPEG, shrunk the same way (`BenchmarkLargeJPEG`), went from 57.7 ms to 61.1 ms (p=0.310). The large image was not faster, so the change was reverted.

bimg, vipsgen, imaging, and Sharp were not timed here. They are not dependencies of this module. `benchmarks/README.md` says how to run them when they are installed. No numbers for them are included.

An `Observer` receives stage events. `BytesWithStats` records duration and `vips.ReadVipsMemStats`. Neither imports Prometheus or OpenTelemetry.
