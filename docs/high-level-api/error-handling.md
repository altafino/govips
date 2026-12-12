# Error handling

Terminal calls return an `*img.Error`. `Unwrap` exposes a sentinel, so `errors.Is` and `errors.As` work.

| Sentinel | When |
| --- | --- |
| `ErrInvalidInput` | Bad quality, empty path, bad base64, nil reader. |
| `ErrInvalidDimensions` | Negative size, crop outside the frame. |
| `ErrUnsupportedFormat` | Bytes that are not a known image, or a format excluded by `AllowedOutputs`. |
| `ErrUnsupportedOperation` | Read-only container, or an operation the image cannot accept. |
| `ErrCodecUnavailable` | This libvips build cannot encode the container. |
| `ErrDecodeFailed` | libvips rejected the input. |
| `ErrEncodeFailed` | libvips rejected the output. |
| `ErrImageTooLarge` | Input bytes or pixels over the limit. |
| `ErrOutputTooLarge` | Encoded buffer over `MaxOutputBytes`. |
| `ErrResourceLimit` | Too many frames, or the context is done. |
| `ErrInvalidPipeline` | Empty or duplicate variant names. |
| `ErrTargetSizeUnreachable` | `MaxFileSize` was not met. |

Invalid parameters do not panic. They stick to the chain until the terminal call.
