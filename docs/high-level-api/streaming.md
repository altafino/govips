# Streaming

`FromBytes` and `FromFile` do not copy the caller's buffer and do not open the file until a terminal call. The caller must not mutate the byte slice until that call returns.

`FromReader` streams through `vips.LoadImageFromReader` when the plan is sequential and does not need a thumbnail loader. Convolution, perspective, smart crop, watermarks, and variants need random access, so the reader is buffered up to `MaxInputBytes`. A fused thumbnail also buffers a non-file reader, because the thumbnail loader takes a buffer or a path. `Explain` records that reason.

`image.Image` is already decoded. `FromVips` copies the caller's `ImageRef` at execution and does not close it. `Image.Vips` returns a new reference the caller must `Close`.

`WriteTo` uses a streaming saver for JPEG, PNG, WebP, GIF, TIFF, and HEIF when `MaxFileSize` and `QualityRange` are not set. Other formats and size searches encode to a buffer, check the limit, then write.

`FromBase64` accepts raw base64 and a `data:` URL. `FromDataURL` requires the `data:` prefix.
