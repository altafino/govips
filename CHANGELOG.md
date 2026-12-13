# Changelog

High-level image API on `dev`, module `github.com/altafino/govips/v2`. The `vips` package stays the libvips engine. Dates below are the day the work landed.

## 2026-12-13

Released as `v2.0.1`. No public API change.

### Changed

- `Image`, `Pipeline`, and `Branch` no longer allocate a closure on each fluent step. The source, branch name, path, and writer live on the operation state, and package functions rebuild the value.
- `Bytes` and the other terminal calls compile the plan without the `Explain` note list. `Explain` still records those notes.

### Measured

- `BenchmarkThumbnailImg`, six runs, same machine and concurrency 1 as below. Allocations went from 101/op and 5.46 KiB/op to 93/op and 5.29 KiB/op. Time stayed at 4.94 ms/op (benchstat p=0.937).
- Paired six-run comparison after that change. Median `img` 4.56 ms, median direct `vips` 4.92 ms. Samples overlap. `img` used 93 allocations and about 5.3 KB. Direct `vips` used 79 allocations and about 2.9 KB.
- Starting libvips at `GOMAXPROCS` (32) was not kept. The 640×480 thumbnail went from 4.94 ms to 5.77 ms (+17%, p=0.002). A 4000×3000 JPEG (`BenchmarkLargeJPEG`) went from 57.7 ms to 61.1 ms (p=0.310). `vips.Startup(nil)` still starts one worker thread.

### Commits

- `7f7800a` perf(img): drop per-step closures on the image chain

## 2026-12-12

### Added

- Package `img`: a lazy, immutable processing chain. Methods copy a small operation list. Pixels are decoded only at a terminal call: `Bytes`, `BytesWithStats`, `Save`, `WriteTo`, `Image`, `Metadata`, `Info`, `Execute`, `Vips`.
- Sources: `FromFile`, `FromBytes`, `FromReader`, `FromImage`, `FromBase64`, `FromDataURL`, `FromVips`. `FromVips` copies the caller's `ImageRef` at execution and does not close it.
- Reusable `Pipeline` with `Clone`, `Append`, and `Validate`. A template can be used from several goroutines. Each execution has its own image.
- Geometry: `Resize`, `ResizeWidth`, `ResizeHeight`, `Fit`, `Contain`, `Cover`, `Fill`, `Stretch`, `Thumbnail`, `Crop`, `Extract`, `SmartCrop`, `Pad`, `Extend`, `Trim`, `Scale`, `Zoom`, `Rotate`, `AutoOrient`, `Flip`, `Flop`, `Mirror`, `Transpose`.
- Geometry modifiers: `WithoutEnlargement`, `WithoutReduction`, `Gravity`, `Focus`, `Kernel`, `Background`. They attach to the previous geometry step, or become the default for the next one.
- Adjustments: `Brightness`, `Contrast`, `Saturation`, `Hue`, `Gamma`, `Exposure`, `Normalize`, `Grayscale`, `Invert`, `Threshold`, `Tint`.
- Filters: `Blur`, `GaussianBlur`, `Sharpen`, `Median`, `ReduceNoise`, `Pixelate`, `Edges`, `Convolve`.
- Transforms: `Affine`, `Perspective` (homography resampled with `Mapim`), `RemoveBackground`, `EnsureAlpha`, `ExtractAlpha`, `Flatten`.
- Color: `RGB`, `SRGB`, `CMYK`, `LAB`, `ConvertICC`, `RemoveProfile`, `KeepProfile`. `RGB()` produces 8-bit sRGB.
- Formats: `JPEG`, `PNG`, `WebP`, `AVIF`, `GIF`, `TIFF`, `HEIF`, `HEIC`, `JXL`, `BMP`, `ICO`, plus `*WithOptions`, `OriginalFormat`, and `UseFormat`. Discovery via `SupportedFormats`, `CanRead`, `CanWrite`, `Capabilities`.
- Optimization: `Optimize`, `AutoFormat`, `MaxFileSize`, `QualityRange`, `AllowResize`, and profiles `Web`, `Thumbnail`, `Avatar`, `SocialMedia`, `Ecommerce`, `Mobile`, `HighQuality`, `Lossless`, `Archive`.
- Variants: `Variant` returns a `Branch`. `Variants`, `ParallelVariants`, `FailFast`, `ToFile`, `ToWriter`. One source load, then a copy per branch.
- Batch: `Batch` returns a `BatchJob` with `Pipeline`, `Workers`, `FailFast`, `BestEffort`, `Unordered`, `Progress`, `MemoryLimit`, `Execute`, and `Stream`. Worker count is capped by `GOMAXPROCS / libvips concurrency`.
- Watermarks and layout: image and text marks, opacity, gravity, margin, absolute and relative position, tile, blend modes. `StackHorizontal`, `StackVertical`, `SideBySide`, `Grid`, `Canvas`.
- Metadata: `Info` and `Metadata` without running geometry. `StripMetadata`, `StripGPS`, `KeepMetadata`, `KeepICC`, `KeepEXIF`, `KeepProfile`. `AutoOrient` clears the orientation tag.
- Animation: `AllFrames`, `FirstFrame`, `Frame`, `Page`, `FrameDelay`, `LoopCount`. Multi-page files are counted before every frame is loaded.
- Safety: `Limits`, `DefaultLimits`, `ServerLimits`, a hard ceiling, context cancellation between operations, and `SetKill` on the active image.
- Errors: sentinels from `ErrInvalidInput` through `ErrTargetSizeUnreachable`, wrapped so `errors.Is` and `errors.As` work.
- Diagnostics: `Explain`, `BytesWithStats`, and an optional `Observer`. No Prometheus or OpenTelemetry dependency.
- Package `imghttp`: `FromRequest`, Accept negotiation, `Respond`, `Cache-Control`, ETag, `If-None-Match`, body size limits, request context.
- `vips` wrappers used by `img`, with no new C: `ImageRef.Convolve`, `ImageRef.Affine`, `ImageRef.Threshold`, `ImageRef.Adopt`, `Concurrency`.
- Guides under `docs/high-level-api/`, architecture notes, runnable `Example` functions, and `examples/img/resize`.

### Changed

- `Resize(width, height)` with both sides set fits inside the box and keeps aspect ratio. Exact pixels are `Fill` or `Cover`.
- README now leads with the high-level chain and points at the guides.

### Fixed

- Thumbnail fusion does not pass `autorotate` to PNG or BMP loaders. Those loaders reject the property. JPEG still receives an explicit autorotate flag.
- Animated containers are not fused into a single-frame thumbnail load.

### Measured

- Thumbnail, 640×480 JPEG to 160×120 JPEG quality 80, Intel Core i9-14900KF, libvips 8.18.7, Go 1.27.5, govips concurrency 1. Median `img` 4.97 ms, median direct `vips` 4.87 ms. `img` used 101 allocations and about 5.6 KB. Direct `vips` used 79 allocations and about 3.0 KB. Samples overlap.
- Statement coverage: `img` 82.7% (2081/2516), `imghttp` 94.6% (318/336). `go test -race ./img/ ./imghttp/` passed.

### Commits

- `7119e31` feat(vips): expose convolution, affine, and threshold
- `9e5777a` feat(img): add a lazy high-level image pipeline
- `59ac5aa` test(img): cover pipeline behavior, leaks, and thumbnail cost
- `7f2cacd` feat(imghttp): serve images from net/http without a framework
- `c2ef4ec` docs(img): document the high-level API and record measured results
- `125f973` docs(img): record the phase 2 commit list
