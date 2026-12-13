# Phase 2 final report

## Summary

`img` is a lazy image pipeline on the existing `vips` engine. `imghttp` adapts it to `net/http`. The low-level `vips` API is still there. No second libvips binding and no new C symbols were added. A few exported wrappers call generated operations that were already in the package: `ImageRef.Convolve`, `ImageRef.Affine`, `ImageRef.Threshold`, `ImageRef.Adopt`, and `Concurrency`.

Chains are values. Each method copies the operation list. Pixels are decoded at `Bytes`, `Save`, `WriteTo`, `Image`, `Metadata`, `Info`, `Execute`, or `Vips`. A `Pipeline` can be shared across goroutines. An `ImageRef` cannot.

## Public API

Constructors: `FromFile`, `FromBytes`, `FromReader`, `FromImage`, `FromBase64`, `FromDataURL`, `FromVips`.

Geometry, color, filters, watermarks, formats, profiles, variants, and batch are methods on that chain. `Variant` returns a `Branch`. `Batch` returns a `BatchJob`. Go cannot use one name for both the function and the type.

`Resize(w, h)` with both sides set fits inside the box. `Cover` crops, `Contain` pads, `Fill` stretches. `RGB()` produces sRGB.

## Comparison

| | img | bimg | sharp | direct vips |
| --- | --- | --- | --- | --- |
| Style | Immutable chain | One options struct | Mutable chain | Method plus error |
| Engine | This fork's libvips bindings | libvips | libvips | libvips |
| Several outputs | `Variants` | Separate calls | Separate calls | Separate calls |
| HTTP | Optional `imghttp` | Application code | Application code | Application code |

No source from those projects was copied.

## Tests

`go test ./img/ ./imghttp/` passes. `go test -race ./img/ ./imghttp/` passes. A fuzz seed for `FromBytes` is included. A 25-iteration leak check watches `vips.OpenImageRefs`.

Statement coverage, measured with `go test -coverprofile` and merged by taking the highest hit count per block:

- `img`: 2081/2516 = 82.7%
- `imghttp`: 318/336 = 94.6%

The `img` figure is under the 90% goal. Most uncovered statements are the `return wrap(...)` after a libvips error. A test that applied operations to a closed image segfaulted in `FindTrim`, so that approach was rejected.

## Benchmark

`go test -bench=BenchmarkThumbnail -benchmem -benchtime=200ms -count=3 ./img/`

Host: Intel Core i9-14900KF, 32 threads. libvips 8.18.7. Go 1.27.5. govips concurrency 1. Work: 640x480 JPEG in memory, shrink-on-load to 160x120, JPEG quality 80.

| | img | direct vips |
| --- | --- | --- |
| samples, ns/op | 5033001, 4490577, 4969928 | 4082443, 4871276, 4881909 |
| median | 4969928 ns | 4871276 ns |
| allocs | 101, about 5.6 KB | 79, about 3.0 KB |

The median `img` sample is about 2% slower than the median direct call. The ranges overlap. Go allocates more. bimg, vipsgen, imaging, and Sharp were not installed, so they are not in this table.

These three samples are the phase 2 run. The later six-run numbers, after the allocation cut, are in [performance.md](../high-level-api/performance.md).

## Formats

Whatever this libvips reports through `CanRead` and `CanWrite`. On the machine used for the tests that included JPEG, PNG, WebP, GIF, TIFF, HEIF, AVIF, JXL, JPEG 2000, BMP via magick, PDF and SVG read-only. ICO is offered only when magick is present and may still fail if the coder is missing.

## Limits

Default limits are 256 MiB and 100 megapixels, clamped to 2 GiB and 500 megapixels. `ServerLimits` is 20 MiB, 50 megapixels, 100 frames, 10 seconds. Cancellation is checked between operations and sets the libvips kill flag. It does not promise that a running codec returns at once.

## Known limits

- No JSON pipeline import.
- Perspective is a `Mapim` homography, at most 16 megapixels.
- Color-key removal materializes an 8-bit sRGB image in Go.
- Noise reduction is spatial.
- Batch memory limits follow `ReadVipsMemStats`, which includes the process cache.
- `img` never calls `vips.Shutdown`.

## Follow-ups

- Cover the libvips error returns without closing the image out from under C.
- A replayable pipeline encoding, if a service needs to store chains.
- Optional benchmark module for bimg and Sharp when those tools are present.

## Git

Pushed to `origin/dev`:

- `7119e31` feat(vips): expose convolution, affine, and threshold
- `9e5777a` feat(img): add a lazy high-level image pipeline
- `59ac5aa` test(img): cover pipeline behavior, leaks, and thumbnail cost
- `7f2cacd` feat(imghttp): serve images from net/http without a framework
- `c2ef4ec` docs(img): document the high-level API and record measured results

CI is the GitHub Actions workflow `.github/workflows/build.yml`. The run for this push had not finished when this report was written.
