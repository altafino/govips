# High-level `img` API

`img` is a lazy image-processing API on top of the existing `vips` package. `imghttp` is an optional `net/http` adapter. Neither package adds CGO or a second libvips binding.

```text
Application
    |
    v
img  /  imghttp
    |
    v
immutable operation list
    |
    v
optimizer (fuse, drop identities, choose a loader)
    |
    v
vips.ImageRef
    |
    v
libvips
```

## Pipeline model

Two exported chain types share one generic implementation (`stream[T]`):

- `Image` is a source plus an operation list. Constructors are `FromFile`, `FromBytes`, `FromReader`, `FromImage`, `FromBase64`, and `FromVips`.
- `Pipeline` is the same list without a source. `NewPipeline` builds a template. `FromFile` and the other `From*` methods on a pipeline copy the list into a new `Image`.

Each method copies the operation slice and returns a new value. Operations are immutable after they are created. Copying the slice is the whole cost of chaining; pixels are not touched.

This is an immutable value pipeline, not a mutable builder. A mutable builder would need a mutex or a mandatory `Clone` to make `avatar.FromBytes(a)` safe next to `avatar.FromBytes(b)`. The operation list is small, so the copy is cheaper than sharing a pointer and documenting a lock. `Clone` is still available and is a value copy. `Append` concatenates two lists. Later encode settings win.

Configuration errors (quality out of range, empty variant name, negative crop) are stored on the value and returned by the terminal call. Invalid input does not panic.

`Explain` compiles the same plan the executor uses and does not decode pixels.

## Terminal operations

| Call | Result |
| --- | --- |
| `Bytes` | Encoded buffer. |
| `BytesWithStats` | Encoded buffer plus measured stats. |
| `Save` | Writes a file. The encode matches `Bytes`. |
| `WriteTo` | Writes an `io.Writer`. Uses a streaming saver when the size is not being searched. |
| `Image` | A standard `image.Image` in 8-bit sRGB. |
| `Metadata` | Header fields only. |
| `Info` | Header fields plus EXIF, ICC, and GPS when those records exist. |
| `Execute` | One result, or one result per variant. |
| `Vips` | A new `*vips.ImageRef` the caller must `Close`. |
| `Explain` | The plan. Not a terminal encode. |

## Ownership

- `FromVips` does not close the caller's `ImageRef`. Execution copies it and closes only the copy.
- `Vips` transfers a new reference to the caller.
- `FromBytes` and `FromBase64` do not copy the buffer. The caller must not mutate it until the terminal call returns.
- File loads keep the file path and open it at execution time.
- A generic `io.Reader` is streamed through `vips.LoadImageFromReader` when the plan is sequential. Random-access operations (convolution, perspective, smart crop, watermarks, variants) buffer the reader up to `MaxInputBytes`. `Explain` records that reason.
- `image.Image` is already decoded. That path cannot stream.
- Composite helpers render each child to its own `ImageRef`, join those refs, and close them.

`ImageRef` is never shared across goroutines. Variant execution copies the base image once per variant before any parallel work. Batch workers each load their own file.

## Optimizer

The optimizer will not reorder operations that change pixels. It may:

- Drop mathematical no-ops (scale 1, brightness 1, contrast 1, exposure 0, rotate 0).
- Fuse a leading `Fit`, `Cover`, `Thumbnail`, or single-axis resize into `LoadThumbnailFromFile` / `LoadThumbnailFromBuffer` for JPEG, PNG, and BMP when no earlier pixel operation exists. Animated containers are not fused, so frames are not discarded. Autorotate is passed explicitly so a fused thumbnail does not rotate unless `AutoOrient` was requested.
- Apply metadata policy at encode time via `StripMetadata` and `ForeignKeep`.
- Share one decode across variants, then copy.

## Geometry

Modifiers (`WithoutEnlargement`, `WithoutReduction`, `Gravity`, `Focus`, `Kernel`, `Background`) rewrite the previous geometry operation when there is one, otherwise they become the default for the next one.

- `Resize(w, h)` with one side `0` keeps the aspect ratio. With both sides set it is `Fit`.
- `Fit` scales inside the box. One axis may be shorter than the target.
- `Contain` is `Fit` plus padding to the exact box.
- `Cover` scales to fill the box and crops. `Focus` is a fractional point in `[0,1]`. `Gravity` is the named equivalent.
- `Fill` and `Stretch` hit the exact box and do not keep the aspect ratio.
- `Thumbnail` is `Fit` plus no enlargement, and it is the usual shrink-on-load candidate.
- `SmartCrop` with no size turns the previous `Thumbnail` or `Cover` into an attention crop of that size. Alone, it attention-crops to a square.

`AutoOrient` runs libvips autorotate and then removes the orientation tag so a kept EXIF block cannot rotate the image again.

## Metadata default

Metadata is kept unless `StripMetadata` is set. `KeepICC` and `KeepEXIF` narrow a previous strip. `StripGPS` removes GPS EXIF fields and leaves the rest of the policy alone. `KeepMetadata` restores the default.

## Limits

The zero `Limits` value means `DefaultLimits`: 256 MiB input and output, 16384 px on a side, 100 megapixels, 256 frames, no timeout. Values are clamped to a hard ceiling (2 GiB, 65535 px, 500 megapixels, 10000 frames). `ServerLimits` is the strict server profile: 20 MiB input, 50 megapixels, 100 frames, 10 seconds.

Pixel limits are checked after the header is available and before encode. `MaxInputBytes` is checked from the file size or a counting reader before a full raster is required. Context cancellation is checked between operations and sets the libvips kill flag. An in-flight native codec call is not guaranteed to return immediately.

`img` never calls `vips.Shutdown`. `Init` forwards to `vips.Startup`. Loaders also start libvips on demand.

## Errors

Sentinel errors wrap with `fmt.Errorf` and `%w`, so `errors.Is` and `errors.As` work. The categories are `ErrInvalidInput`, `ErrInvalidDimensions`, `ErrUnsupportedFormat`, `ErrUnsupportedOperation`, `ErrCodecUnavailable`, `ErrDecodeFailed`, `ErrEncodeFailed`, `ErrImageTooLarge`, `ErrOutputTooLarge`, `ErrResourceLimit`, `ErrInvalidPipeline`, and `ErrTargetSizeUnreachable`.

## What this package does not do

- No new CGO. Convolution, affine, and threshold call existing generated operations through small exported `vips` wrappers. Color-key removal materializes pixels in Go because libvips has no single public color-key operator.
- Perspective is a homography resampled with `Mapim`, not a separate libvips perspective operator.
- Noise reduction is a spatial median or mild blur, not a learned denoiser.
- `Explain` is the supported description of a pipeline. There is no JSON import. In-process `Clone` and `Append` are the reuse path.
- Codec lists follow the local libvips build. Unavailable coders are not reported as supported.
- Batch memory pauses use `vips.ReadVipsMemStats`. That is best-effort. The libvips operation cache is process-global.
- libvips thread count is read with `vips.Concurrency`. Batch workers are capped so Go workers times that count stay within `GOMAXPROCS`.
