# Performance

The optimizer drops mathematical no-ops and, for a leading `Fit`, `Cover`, or `Thumbnail` of a still JPEG, PNG, or BMP, loads through libvips thumbnail. Animated containers are not fused. JPEG autorotate is passed only for JPEG, because PNG thumbnail rejects an `autorotate` option string. Operations are not reordered.

`Explain` builds that plan without a pixel decode.

## Thumbnail benchmark

Command, from the repository root:

```bash
go test -bench=BenchmarkThumbnail -benchmem -benchtime=200ms -count=3 ./img/
```

Machine: Intel Core i9-14900KF, 32 threads, libvips 8.18.7, Go 1.27.5, govips concurrency 1. Source: a 640x480 JPEG held in memory. Both sides shrink-on-load to 160x120 and encode JPEG quality 80.

| Run | img ns/op | img B/op | img allocs | vips ns/op | vips B/op | vips allocs |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 5033001 | 5621 | 101 | 4082443 | 2974 | 79 |
| 2 | 4490577 | 5610 | 101 | 4871276 | 2984 | 79 |
| 3 | 4969928 | 5621 | 101 | 4881909 | 2980 | 79 |

Median img 4.97 ms, median direct vips 4.87 ms, about 2% slower on this sample. The samples overlap. img allocates more in Go (about 5.6 KB and 101 allocs versus 3.0 KB and 79). This is one operation on one machine. It is not a claim about every pipeline.

bimg, vipsgen, imaging, and Sharp were not timed here. They are not dependencies of this module. `benchmarks/README.md` says how to run them when they are installed. No numbers for them are included.

An `Observer` receives stage events. `BytesWithStats` records duration and `vips.ReadVipsMemStats`. Neither imports Prometheus or OpenTelemetry.
