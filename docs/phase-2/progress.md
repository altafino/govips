# Phase 2 progress

Branch: `dev`. Package: `github.com/altafino/govips/v2/img`. HTTP: `imghttp`.

## Milestones

- [x] M1 Architecture notes
- [x] M2 Core pipeline, sources, terminals, resize, formats
- [x] M3 Geometry, filters, color, metadata, watermarks, compositing
- [x] M4 Optimization, variants, reusable pipelines, batch, animation
- [x] M5 Streaming, cancellation, limits, imghttp, observability, optimizer
- [x] M6 Tests, race, leaks, fuzz seed, benchmarks
- [x] M7 Documentation, examples, README, final report

## Requirements

### Developer experience

- [x] Lazy chain for resize, convert, optimize, thumbnail, metadata, and `image.Image`

### Pipeline

- [x] Immutable chain, deferred execution, accumulated errors, context, reusable templates

### Sources

- [x] Bytes, reader, seeker, file, `image.Image`, `ImageRef`, base64, data URL
- [x] `FromVips` does not close the caller reference

### Geometry

- [x] Resize, Fit, Fill, Cover, Contain, Stretch, Thumbnail, crop, pad, extend, trim, rotate, orient, flip, flop, transpose, zoom
- [x] Enlargement control, gravity, focus, kernel, background

### Adjustments, filters, color

- [x] Brightness through tint
- [x] Blur, sharpen, median, noise reduction, pixelate, edges, convolve
- [x] Affine, perspective (`Mapim` homography), color-key, alpha, flatten
- [x] Color spaces and ICC. `RGB()` is sRGB because libvips has no route from sRGB to the RGB tag.

### Formats

- [x] JPEG, PNG, WebP, AVIF, HEIF, GIF, TIFF, SVG, PDF, JXL, BMP, ICO as the local build allows
- [x] `SupportedFormats`, `CanRead`, `CanWrite`, `Capabilities`

### Optimization

- [x] `Optimize`, `AutoFormat`, `MaxFileSize`, `QualityRange`, profiles, stats

### Variants, pipelines, batch

- [x] Named variants, shared load, per-variant errors, fail-fast and best-effort
- [x] Reusable pipeline, clone, append
- [x] Bounded batch, progress, ordered and streaming results

### Watermarks and compositing

- [x] Image and text watermarks, opacity, gravity, margin, tile, blend
- [x] Stack, side-by-side, grid, canvas

### Metadata and animation

- [x] Info without running geometry
- [x] Strip, keep, GPS
- [x] All frames, frame, page, delay, loop

### HTTP

- [x] `imghttp` Accept negotiation, response writing, cache, ETag, limits, context

### Safety, errors, performance, observability

- [x] Limits and server profile
- [x] Sentinel errors
- [x] `Explain`
- [x] `BytesWithStats` and optional observer
- [x] Benchmarks against direct govips. External tools were not installed and are not invented.

### Docs

- [x] `docs/high-level-api/*`, examples, README, final report

## Measured gaps

- `img` statement coverage on this machine is 82.7% (2081/2516), under the 90% target. `imghttp` is 94.6% (318/336). The remaining `img` lines are mostly the error return after a libvips call. Driving those with a closed `ImageRef` segfaults inside libvips, so they were left uncovered.
- JSON import of a pipeline is not implemented. `Explain` is the description. `Clone` and `Append` are the reuse path.
- Noise reduction is a median or a mild blur, not a learned denoiser.
- Perspective is a homography resampled with `Mapim`, capped at 16 megapixels.
