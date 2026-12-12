# High-level image API

`img` processes images through libvips without asking the caller to manage `ImageRef` lifetimes. Work is recorded on an immutable value and runs at a terminal call.

```go
buf, err := img.FromFile("input.jpg").Fit(800, 600).JPEG(85).Bytes()
```

| Topic | Document |
| --- | --- |
| First program | [quickstart](quickstart.md) |
| Install | [installation](installation.md) |
| Chains and reuse | [pipelines](pipelines.md) |
| Resize, cover, contain | [resizing](resizing.md) |
| File size and profiles | [optimization](optimization.md) |
| Codecs | [formats](formats.md) |
| EXIF, ICC, GPS | [metadata](metadata.md) |
| Readers and writers | [streaming](streaming.md) |
| Many files | [batch-processing](batch-processing.md) |
| Several outputs | [variants](variants.md) |
| net/http | [http](http.md) |
| Measured cost | [performance](performance.md) |
| Limits | [resource-management](resource-management.md) |
| errors.Is | [error-handling](error-handling.md) |
| From bimg | [migration-from-bimg](migration-from-bimg.md) |
| From vips | [migration-from-govips](migration-from-govips.md) |

Architecture notes are in [docs/architecture](../architecture/high-level-api.md).

What shipped, and what is still open: [CHANGELOG.md](../../CHANGELOG.md), [BACKLOG.md](../../BACKLOG.md).

The same guide is published at [altafino.github.io/govips](https://altafino.github.io/govips/).
