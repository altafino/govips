# Quick start

```go
package main

import (
    "os"

    "github.com/altafino/govips/v2/img"
)

func main() {
    buf, err := img.FromFile("input.jpg").
        AutoOrient().
        Fit(800, 600).
        StripMetadata().
        JPEG(85).
        Bytes()
    if err != nil {
        panic(err)
    }
    if err := os.WriteFile("out.jpg", buf, 0o644); err != nil {
        panic(err)
    }
}
```

`img` starts libvips on first use. Do not call `vips.Shutdown` if later code, including `img`, still needs it. Shutdown cannot be undone.

`Fit` keeps the aspect ratio inside the box. `JPEG(85)` sets the container and the quality. `Bytes` is the call that decodes, transforms, and encodes.
