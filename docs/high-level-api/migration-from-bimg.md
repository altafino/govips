# From bimg

bimg takes one options struct and returns bytes. The same job in `img` is a chain whose format method replaces the options struct's type field.

```go
// bimg
out, err := bimg.NewImage(in).Process(bimg.Options{Width: 800, Height: 600, Quality: 85, Type: bimg.JPEG})

// img
out, err := img.FromBytes(in).Fit(800, 600).JPEG(85).Bytes()
```

bimg's resize often fits inside the box. `Fit` does that. Cropping to both dimensions is `Cover`, not `Resize`.

bimg's `StripMetadata` equivalent is `StripMetadata`. The default here is to keep metadata.

Codec checks are `img.CanWrite` at runtime rather than a boolean compiled into bimg's build tags. Both libraries need libvips. `img` does not wrap bimg and does not copy its source.
