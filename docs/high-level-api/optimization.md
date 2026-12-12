# Optimization

`Optimize` turns on encoder flags such as JPEG optimize-coding and a moderate WebP effort. It does not change pixel dimensions and it does not claim the file looks the same.

`AutoFormat` picks a container this process can write:

- More than one frame: WebP, then GIF, then PNG.
- An alpha channel: WebP, then PNG.
- Otherwise a low histogram entropy (below 4) prefers PNG. A higher entropy prefers WebP, then JPEG.

Entropy is a cheap statistic, not a perceptual score.

`MaxFileSize(n)` binary-searches quality, at most eight encodes. On libvips 8.17.4+ a WebP target with no `QualityRange` uses libwebp `target_size` once and still checks the byte count. If the size is not met, the error is `ErrTargetSizeUnreachable`. Dimensions stay as specified unless `AllowResize` is set. That flag may scale by 15 percent up to four more times.

`QualityRange(min, max)` clamps the search to 1..100.

`BytesWithStats` reports input and output sizes, the ratio of those sizes, format, quality, duration, attempt count, and the libvips high-water allocation. The ratio is not a visual quality score.

Profiles are pipelines. The ones that resize say so.

| Profile | Behavior |
| --- | --- |
| `Web` | Fit inside 1920, no enlargement, strip metadata, WebP 80. |
| `Thumbnail` | Cover 300, strip, WebP 75. |
| `Avatar` | Cover 256, strip, WebP 80. |
| `SocialMedia` | Cover 1200x630, strip, JPEG 85. |
| `Ecommerce` | Fit inside 2000, no enlargement, strip, WebP 85. |
| `Mobile` | Fit inside 1280, no enlargement, strip, WebP 75. |
| `HighQuality` | JPEG 95, keep metadata, no resize. |
| `Lossless` | PNG, no resize. |
| `Archive` | TIFF, keep metadata, no resize. |

```go
buf, err := img.FromBytes(data).Profile(img.Ecommerce).Bytes()
```
