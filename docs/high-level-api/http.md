# HTTP

`imghttp` is optional. The core package does not import `net/http`.

```go
err := imghttp.FromRequest(r).
    Fit(1200, 1200).
    AutoFormat().
    Respond(w)
```

`FromRequest` uses `img.ServerLimits` (20 MiB, 50 megapixels, 100 frames, 10 seconds) and the request context. `Respond` reads the body up to `MaxInputBytes`, picks a writable type from `Accept` when `AutoFormat` was set, and writes `Content-Type`. The default `Cache-Control` is `public, max-age=3600`. `CacheControl("")` omits it.

The ETag is a hash of the pipeline plan and the body. A matching `If-None-Match` returns 304 and does not encode. `DisableETag` turns that off.

There is no chi or Gin dependency. A handler is a normal `http.HandlerFunc` that calls `Respond`.
