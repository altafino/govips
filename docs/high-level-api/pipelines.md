# Pipelines

Each method returns a new value and copies the operation list. The image is not decoded. Two goroutines may call `FromBytes` on the same `Pipeline` at the same time. They do not share an `ImageRef`.

```go
avatar := img.NewPipeline().
    AutoOrient().
    Cover(256, 256).
    StripMetadata().
    WebP(80)

first, err := avatar.FromBytes(a).Bytes()
second, err := avatar.FromBytes(b).Bytes()
```

`Clone` is a value copy. `Append` places the second pipeline after the first. If both set a format, the second wins. `Validate` returns the first configuration error without decoding.

Configuration errors, such as `JPEG(0)`, are stored on the value and returned by `Bytes`, `Save`, `WriteTo`, `Image`, `Metadata`, `Info`, `Execute`, or `Vips`.

`Explain` returns the plan: requested operations, notes about dropped no-ops and thumbnail fusion, the order that will run, and whether a reader will be streamed. It does not decode pixels.

There is no JSON import. `Explain().String()` is a stable description for logs and ETags. In-process reuse is `Clone` and `Append`.
