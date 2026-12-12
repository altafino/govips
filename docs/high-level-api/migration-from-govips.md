# From the vips package

The `vips` package is unchanged for existing callers. `img` is an additional package.

```go
// vips
ref, err := vips.NewImageFromFile("in.jpg")
if err != nil { return err }
defer ref.Close()
if err := ref.AutoRotate(); err != nil { return err }
if err := ref.Resize(0.5, vips.KernelLanczos3); err != nil { return err }
buf, _, err := ref.ExportJpeg(&vips.JpegExportParams{Quality: 85})

// img
buf, err := img.FromFile("in.jpg").AutoOrient().Scale(0.5).JPEG(85).Bytes()
```

`Resize` on `ImageRef` takes a scale. `img.Resize` takes pixels. Use `Scale` when you have a factor.

When the chain is not enough, render and take ownership of a reference:

```go
ref, err := img.FromFile("in.jpg").Fit(1000, 1000).Vips()
if err != nil { return err }
defer ref.Close()
```

`FromVips(ref)` copies `ref` at execution time. The caller still closes `ref`.

Do not share one `ImageRef` across goroutines. Share a `Pipeline` instead.
