# Competitor comparison

This note records what the `img` API takes from other image libraries and what it deliberately does not copy. No source from those projects is vendored. govips remains MIT. libvips is used only through the existing bindings.

## davidbyttow/govips and this fork

The low-level `vips` package stays the engine: `ImageRef`, import and export params, thumbnail loaders, streaming savers, and the generated operation set. `img` does not duplicate those bindings.

What we keep visible only as an escape hatch: `FromVips` and `Image.Vips`. Callers who need a libvips operation `img` does not wrap drop to `*vips.ImageRef` and own that reference.

What we do not expose on the default path: C strings, `VipsImage` pointers, per-call error buffers, and manual `Close` on every step.

## bimg

bimg's strength is a short call: read bytes, resize, write bytes. `img.FromBytes(data).Resize(800, 600).JPEG(85).Bytes()` matches that length without a single options struct that mixes every format.

bimg's `Options` struct makes illegal combinations easy to represent. `img` uses chain methods plus typed `*Options` structs so JPEG settings cannot be passed to a WebP encode. Format support is queried at runtime with `CanRead` and `CanWrite` instead of a fixed compile-time list.

## sharp

Sharp's fluent chain is the model for lazy evaluation, `resize` fit modes, and `withoutEnlargement`. The geometry names in `img` follow that split: `Fit`, `Cover`, `Contain`, `Fill`.

Sharp mutates a pipeline object and clones on branch. `img` returns a new value from each method so two goroutines can share a template without `Clone`. The cost is a copied operation slice, not a copied image.

Sharp's `composite` and text overlay map to `Watermark`. Sharp's `toFormat` and per-format option objects map to `JPEG`, `WebPWithOptions`, and the other format methods.

## vipsgen and cshum/vipsgen

vipsgen generates direct libvips calls. This fork already has `cmd/vipsgen` for the low-level package. The high-level API does not generate another binding and does not call C. Where a needed operation existed only as an unexported generated function, `vips` gained a small exported wrapper (`Convolve`, `Affine`, `Threshold`, `Concurrency`).

## disintegration/imaging

imaging is pure Go, easy to read, and allocates a full raster per step. `img` keeps the decoded image in libvips until the terminal encode so a resize and a WebP encode are not a JPEG decode plus a PNG round trip. `FromImage` and `Image` exist for code that already holds an `image.Image`.

The benchmark module compares imaging when that module is available. imaging is not a dependency of `github.com/altafino/govips/v2`.

## imgproxy

imgproxy's useful production ideas are the ones `img` implements directly: size and pixel limits, format allow lists, strip-metadata defaults for public images, and several output variants from one source. `img` is a library, not a server. HTTP content negotiation lives in `imghttp` and stays optional.

Variant execution shares the source decode and copies the `ImageRef` per branch so libvips workers do not share a mutable govips handle.

## libvips

Shrink-on-load and `thumbnail` are used when the plan is a leading resize of a still JPEG, PNG, or BMP. Multi-page resize uses the existing page-height handling in `ImageRef.ResizeWithVScale` so animated GIF resize does not collapse to the first frame. Autorotate is explicit. The orientation tag is removed after `AutoOrient` so keeping EXIF does not rotate twice.

libvips concurrency is a process-wide setting owned by `vips.Startup`. `img` reads it and sizes batch pools around it. `img` does not change it.

## API choices that differ from those projects

- Resize with both dimensions set preserves aspect ratio and fits inside the box. Exact pixels are `Fill` or `Cover`. That is easier to explain than a default crop.
- Errors accumulate until a terminal call. Sharp and bimg often return the error from the final write as well; `img` also reports mistakes such as a bad quality value there, with `errors.Is`.
- Optimization never claims two files look the same. `MaxFileSize` searches quality, stops after a fixed number of attempts, and returns `ErrTargetSizeUnreachable` instead of quietly shrinking the image.
- Pipelines are values. They are not JSON. `Explain` prints the plan for logs and future service authors.
