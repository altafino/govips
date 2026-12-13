# Backlog

Checked items shipped on `dev` in the `img` and `imghttp` packages. Unchecked items are still open. Details of what shipped are in [CHANGELOG.md](CHANGELOG.md).

## Pipeline

- [x] Immutable chain. Each method returns a new value
- [x] Lazy execution until a terminal call
- [x] Configuration errors returned from the terminal call
- [x] `Pipeline` reuse across goroutines, with no shared `ImageRef`
- [x] `Clone` and `Append`, later encode settings win
- [x] `Explain` describes the plan without decoding pixels
- [ ] JSON import that can rebuild a pipeline from `Explain`
- [ ] A stored pipeline format for image-processing services

## Sources and ownership

- [x] `[]byte`, file, `io.Reader`, `image.Image`, `*vips.ImageRef`, base64, data URL
- [x] `FromVips` does not close the caller reference
- [x] `Vips()` returns a new reference the caller closes
- [x] Sequential readers stream. Random-access plans buffer up to `MaxInputBytes`
- [x] `Explain` records why a reader was buffered

## Geometry

- [x] `Resize`, `Fit`, `Contain`, `Cover`, `Fill`, `Stretch`, `Thumbnail`
- [x] `Crop`, `Extract`, `SmartCrop`, `Pad`, `Extend`, `Trim`
- [x] `Rotate`, `AutoOrient`, `Flip`, `Flop`, `Mirror`, `Transpose`, `Zoom`, `Scale`
- [x] `WithoutEnlargement`, `WithoutReduction`, `Gravity`, `Focus`, `Kernel`, `Background`
- [x] Shrink-on-load for a leading resize of a still JPEG, PNG, or BMP
- [x] Animated files are not collapsed by that fusion

## Image operations

- [x] Brightness, contrast, saturation, hue, gamma, exposure
- [x] Normalize, grayscale, invert, threshold, tint
- [x] Blur, sharpen, median, pixelate, Sobel edges, convolution
- [x] Spatial noise reduction (median, or a mild blur when sigma is above 2)
- [ ] A denoiser with a measured quality claim
- [x] Affine transform
- [x] Perspective as a four-point homography through `Mapim`, limited to 16 megapixels
- [ ] Perspective as a native libvips operator, if one is adopted upstream
- [x] Color-key background removal by materializing 8-bit sRGB pixels in Go
- [ ] Color-key removal that stays inside libvips
- [x] Alpha add, extract, and flatten
- [x] sRGB, CMYK, LAB, grayscale, ICC convert, ICC remove
- [x] `RGB()` documented as sRGB, because libvips has no sRGB-to-RGB route

## Formats

- [x] JPEG, PNG, WebP, AVIF, GIF, TIFF, HEIF, HEIC, JXL, BMP, ICO, as this libvips build allows
- [x] PDF and SVG read-only, with `ErrUnsupportedOperation` on write
- [x] `SupportedFormats`, `CanRead`, `CanWrite`, `Capabilities`
- [x] Per-format `*WithOptions`
- [ ] A probe that proves the ICO coder can encode, not only that the magick loader is present

## Optimization

- [x] `Optimize` sets encoder effort and does not change dimensions
- [x] `AutoFormat` from frame count, alpha, and histogram entropy
- [x] `MaxFileSize` with at most eight quality attempts
- [x] WebP `TargetSize` on libvips 8.17.4+, result still checked
- [x] `ErrTargetSizeUnreachable` when the size cannot be met
- [x] `AllowResize` is the only path that shrinks to chase a byte budget
- [x] Profiles: Web, Thumbnail, Avatar, SocialMedia, Ecommerce, Mobile, HighQuality, Lossless, Archive
- [x] `BytesWithStats` reports sizes, ratio, format, quality, duration, and attempts
- [ ] Perceptual comparison of `Optimize` or `AutoFormat` output

## Variants, batch, compositing

- [x] Named variants, shared source load, copy per branch
- [x] Fail-fast and best-effort, per-branch errors
- [x] File and writer destinations
- [x] Bounded batch pool, progress callback, ordered and unordered results
- [x] `MemoryLimit` pauses workers using `ReadVipsMemStats`
- [ ] A memory cap that libvips itself enforces, rather than a pause based on the process cache
- [x] Image and text watermarks, opacity, gravity, margin, tile, blend
- [x] Horizontal stack, vertical stack, side-by-side, grid, canvas

## Metadata and animation

- [x] `Info` and `Metadata` without applying geometry
- [x] Width, height, format, MIME, alpha, orientation, pages, frames
- [x] EXIF, GPS keys, ICC, IPTC, delays, loop, resolution, bit depth
- [x] Strip, keep all, keep ICC, keep EXIF, strip GPS
- [x] `AutoOrient` removes the orientation tag
- [x] All frames by default, with `FirstFrame`, `Frame`, and `Page`
- [x] Frame delay and loop count
- [ ] Golden tests for animated WebP, AVIF, and APNG on every CI libvips build
- [ ] Documented frame-delay behaviour for every animated writer, not only GIF

## HTTP

- [x] `imghttp` kept out of the core module's import graph
- [x] Accept negotiation and `AutoFormat`
- [x] `Cache-Control`, ETag, `If-None-Match` 304
- [x] Body limit and request context
- [ ] Example handlers beyond `net/http` (chi, Gin, Echo), as documentation only

## Safety and errors

- [x] Default limits, `ServerLimits`, and a hard ceiling
- [x] Byte limit before decode, pixel limit after the header
- [x] Multi-page files counted before every frame is loaded
- [x] Context checked between operations, kill flag set on the active image
- [ ] Proof that cancellation stops every native codec call already in progress
- [x] Sentinel errors with `errors.Is` and `errors.As`
- [x] Invalid parameters return errors and do not panic

## Quality

- [x] Table tests for geometry, formats, variants, batch, limits, and ownership
- [x] Race detector on `img` and `imghttp`
- [x] Leak check with `OpenImageRefs` over 25 iterations
- [x] Fuzz seed for `FromBytes` (the seed corpus runs in `go test`)
- [ ] `img` statement coverage at or above 90% (measured 82.7%, 2081/2516)
- [x] `imghttp` statement coverage at or above 90% (measured 94.6%, 318/336)
- [ ] Error-return coverage that does not close an `ImageRef` out from under libvips
- [ ] A longer stability run than 25 iterations, gated so CI stays short
- [x] Thumbnail benchmark against direct `vips`, numbers recorded from a real run
- [x] Per-step closures removed from the chain. Thumbnail allocs 101 to 93, time unchanged. Raising libvips threads to `GOMAXPROCS` was slower and was not kept
- [ ] The same benchmark against bimg, vipsgen, imaging, and Sharp when those tools are installed

## Documentation

- [x] Architecture decision for the immutable pipeline
- [x] Competitor notes
- [x] Guides: quickstart, install, pipelines, resizing, optimization, formats, metadata, streaming, batch, variants, HTTP, performance, limits, errors, migrations
- [x] README introduction and feature comparison
- [x] Runnable `Example` functions and `examples/img/resize`
- [x] Phase 2 report
- [ ] CI result for this push filled in after the Actions run finishes
