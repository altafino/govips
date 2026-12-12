# Test report

Go 1.27.5. Counts are from `go test -count=1 -json ./...` unless noted.

## libvips 8.15.1 (Ubuntu 24.04)

| | Result |
| --- | --- |
| `go test -count=1 ./...` | 500 passed, 0 failed, 5 skipped |
| `go test -race -count=1 ./vips` | pass, 104s, 0 data races (after the logging lock) |
| `go vet ./...` | pass |
| `gofmt -l` | clean |
| Handwritten `vips/` statements | 2016/2360 = 85.4% (was 1973/2344 = 84.2%) |
| Generated statements | 372/2177 = 17.1% (unchanged) |
| Whole-module statement total | 45.8% (generated code is most of the unexecuted lines) |

The five skips are pre-existing `t.Skip` calls, not new gaps:

- `TestImage_AutoRotate_0` — orientation differs across libvips versions
- `TestImageRef_WebP__TargetSize` — needs libvips 8.17.4+
- `TestImageRef_CorruptedJPEG` — corruption handling differs across versions
- `TestLoadImageFromReader_SubFormatDetection/bmp.bmp`
- `TestLoadImageFromReader_SubFormatDetection/psd.example.psd`

`cmd/vipsgen` has no tests. Running it rewrites `vips/generated.*` from whatever libvips is installed, so a unit test that calls `Generate` would change the tree. That package is the main handwritten area left outside the 85% figure.

## libvips 8.19.0 (`/opt/vips-8.19`)

`go test -count=1 ./...` passed, including the truncated-PNG thumbnail test. `vips` took 127s. The race detector was run on 8.15.1 only.

## What the new tests cover

- Empty and nil buffers, and a short unrecognized byte slice, for load and thumbnail.
- `ExportJpeg`, `ExportPng`, and `Resize` on a closed `ImageRef` return `ErrImageClosed`. `Close` is idempotent.
- Zero-width and out-of-range `ExtractArea`.
- Truncated PNG with `FailOnError` true and false. Construction of the thumbnail is lazy; the assertion exports the image so libvips evaluates pixels. Strict mode must fail the export. Tolerant mode must produce JPEG bytes. This is the #565 regression.
- Eight goroutines resizing and blurring independent `ImageRef` values.
- Non-seekable `io.Reader` load, a reader that returns `ErrUnexpectedEOF`, and a writer that fails.
- Twenty load/resize/export cycles, checking `OpenImageRefs` returns to its starting value.
- JPEG round-trip plus best-effort WebP and AVIF export (logged, not failed, when the codec is missing).
- `FuzzDetermineImageType` and `FuzzLoadAndResize`, input capped at 64 bytes and 32 KiB. They are run by `go test -fuzz`, not by `go test` alone. The weekly workflow runs each for 30s.

## Areas still thin

- `cmd/vipsgen` introspection and emit paths.
- Generated operation wrappers (17%). They are thin cgo shims; the handwritten bridges are what the tests call.
- Full golden coverage of every format at 8.19. The functional suite passed on 8.19, which reuses the existing goldens. Goldens were not regenerated.
- 8K images, and a long fuzz campaign. Both are opt-in (`GOVIPS_BENCH_LARGE`, the fuzz workflow).
- macOS. Not executed here. Upstream documents a SIGSEGV in `PrintObjectReport` on macOS; the new CI job will show whether that still happens.
