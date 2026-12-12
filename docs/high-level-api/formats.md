# Formats

`JPEG(q)`, `PNG()`, `WebP(q)`, `AVIF(q)`, `GIF()`, `TIFF()`, `HEIF(q)`, `HEIC(q)`, `JXL(q)`, `BMP()`, and `ICO()` set the output container. Quality arguments are 1..100. `*WithOptions` structs set the extra encoder flags (effort, lossless, progressive, TIFF compression).

`OriginalFormat` keeps the container detected from the input when that container can be written. `UseFormat` forces one.

PDF and SVG are read-only. `CanWrite` is false for them and encoding returns `ErrUnsupportedOperation`.

BMP and ICO need the magick loader. AVIF and HEIC are written through the HEIF saver when that saver is present.

`SupportedFormats`, `CanRead`, `CanWrite`, and `Capabilities` follow the libvips build. They do not report a codec that failed to load.

`RGB()` and `SRGB()` both convert to 8-bit sRGB. libvips has no colourspace route from sRGB to a separate RGB tag. `CMYK()`, `LAB()`, and `Grayscale()` use the libvips interpretations. `ConvertICC(path)` and `RemoveProfile()` pass through the existing ICC helpers.
