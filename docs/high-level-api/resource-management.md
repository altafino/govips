# Resource management

`Limits` fields that are zero use `DefaultLimits` for that field, then the result is clamped.

| | Default | Server | Ceiling |
| --- | --- | --- | --- |
| Input bytes | 256 MiB | 20 MiB | 2 GiB |
| Output bytes | 256 MiB | 20 MiB | 2 GiB |
| Width / height | 16384 | 8192 | 65535 |
| Frame pixels | 100 megapixels | 50 megapixels | 500 megapixels |
| Frames / pages | 256 | 100 | 10000 |
| Timeout | none | 10s | n/a |

`ServerLimits` matches the usual upload profile. `AllowedInputs` and `AllowedOutputs` are nil for every codec, or an empty slice for none.

File size is checked before decode. Pixel counts are checked after the header is available and again after each operation. A multi-page file is probed one page at a time when every frame was requested, and the load stops with `ErrResourceLimit` before the rest of the frames are decoded when the count is over the limit.

`WithContext` is checked between operations. The active image's libvips kill flag is set when the context is done. A codec call already inside libvips is not guaranteed to return immediately.

`MaxMemory` on a batch is best-effort. Context cancellation does not unwind libvips thread pools by itself.

Every `ImageRef` created by a terminal call is closed before the call returns, except the reference returned by `Vips`, which the caller owns. `FromVips` never closes the caller's reference.
