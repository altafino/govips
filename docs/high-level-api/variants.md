# Variants

```go
results, err := img.FromFile("product.jpg").
    AutoOrient().
    Variants(
        img.Variant("thumbnail").Cover(150, 150).WebP(75),
        img.Variant("medium").Fit(800, 800).WebP(85),
    ).
    Execute()
```

`Variant` returns a `Branch`. Operations before `Variants` run once. Each branch is applied to its own copy of that image, so branches are not run on one shared `ImageRef`.

`ParallelVariants(n)` is capped the same way as batch workers. `FailFast` cancels the remaining branches after the first error. In-flight native calls are not guaranteed to stop immediately. Without `FailFast`, each `Result.Err` is set on its own and `Execute` returns an error only when every branch fails.

`ToFile` and `ToWriter` store that branch's bytes and also write them. The encode still happens once.
