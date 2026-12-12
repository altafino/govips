# Installation

The module path is `github.com/altafino/govips/v2`. Go 1.27.0 or newer is required. libvips 8.14 or newer must be installed the same way as for the `vips` package. See the repository README.

```bash
go get github.com/altafino/govips/v2/img
```

HTTP helpers:

```bash
go get github.com/altafino/govips/v2/imghttp
```

`imghttp` imports `img` and `net/http` only. It does not import a web framework.

Codecs that this process can use are reported by `img.CanRead`, `img.CanWrite`, and `img.Capabilities`. A missing optional codec returns `ErrCodecUnavailable` at the terminal call. It is not advertised by `CanWrite`.
