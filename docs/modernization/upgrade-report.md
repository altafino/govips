# Upgrade report

Fork of [davidbyttow/govips](https://github.com/davidbyttow/govips) on branch `dev`. Module path is still `github.com/davidbyttow/govips/v2`. Upstream `master` was not modified and nothing was pushed to `davidbyttow/govips`.

Base commit: `795218895ba39be0ec9e007b7f045031220436cc`.

## Summary

| Metric | Before | After |
| --- | --- | --- |
| Go version | declared 1.25.0; measured with 1.27.5 | 1.27.0 language, toolchain go1.27.5 |
| libvips version | 8.15.1 (CI/distro) | 8.15.1 and 8.19.0 both tested |
| Dependencies | testify v1.6.1, x/image v0.41.0, x/net v0.55.0, x/text v0.37.0 | testify v1.12.1, x/image v0.49.0, x/net v0.65.0, x/text v0.45.0 |
| Tests passed | all packages passed; per-test count not collected | 500 passed (`go test -json` on 8.15.1) |
| Tests failed | 0 packages | 0 |
| Tests skipped | not collected | 5, all pre-existing `t.Skip` |
| Code coverage | `vips/` handwritten 84.2%; generated 17.1% | `vips/` handwritten 85.4%; generated 17.1% |
| Benchmark performance | see benchmarks.md | no significant benchstat delta at n=3 |
| Memory consumption | libvips high-water ~58 MiB on 1080p benches (process lifetime) | same shape; Go allocs/op unchanged on JPEG resize |
| CI status | upstream workflow is Go ^1.25 + apt libvips, test only | workflows are in the tree; GitHub Actions has not run because `dev` could not be pushed |

## What changed

- Go language line 1.27.0 and toolchain go1.27.5, from the stable list on https://go.dev/dl/.
- Direct and indirect Go modules updated; unused check/pretty/yaml.v3/spew/difflib requirements dropped. No new major module path.
- Thumbnail load sets libvips `fail_on` from `ImportParams.FailOnError` so libvips 8.19 does not ignore `fail=true` (upstream issue #565).
- Empty thumbnail buffers return `ErrUnsupportedImageFormat` instead of indexing an empty slice.
- `Resize` and `Export*` on a closed image return `ErrImageClosed`.
- Logging handler and verbosity are guarded by a mutex. `go test -race` on `./vips` is clean.
- Tests for the cases above, plus fuzz targets and `BenchmarkModern*`.
- `Makefile`, `Dockerfile`, `scripts/install-libvips.sh`, and GitHub Actions: distro libvips, libvips 8.19, linux arm64, macOS arm64, race, coverage artifact. Fuzz is a weekly workflow, not a pull-request check.
- Generator formats Go output. Bindings were not regenerated, on purpose (see dependencies.md).

## Resolved

- #565, for this fork: strict thumbnail loads fail again when pixels are evaluated, on libvips 8.19.0 and on 8.15.1.
- The logging data race that `-race` reports between `LoggingSettings` and image finalizers.

## Not taken from open upstream pull requests

#564 (WebP ICC), #566 (direct file load), #567 (HEIF encoder), #563 (block untrusted), #562 (`SaveVips`). They add API or change export bytes. This pass does not.

## Compatibility

- Import path unchanged.
- No new major version.
- `ErrImageClosed` is a new exported error.
- `FailOnError: true` on thumbnail is strict again on libvips 8.19. Callers who depended on 8.19 ignoring that flag will see load failures for truncated images. That is the pre-8.19 behavior.
- Minimum libvips stays 8.14+. `Startup` still refuses libvips older than 8.10.
- An `ImageRef` is still not safe to use from more than one goroutine.

Use the fork without changing imports:

```go
require github.com/davidbyttow/govips/v2 v2.20.0

replace github.com/davidbyttow/govips/v2 => github.com/altafino/govips v2.20.0
```

If the module path check rejects that (the fork's `go.mod` still says `github.com/davidbyttow/govips/v2`), use a local checkout:

```go
replace github.com/davidbyttow/govips/v2 => ../govips
```

## Push

`altafino/govips` did not exist (GitHub API 404 on 2026-12-12). The GitHub account connected to this session can read other `altafino` repositories, and the available GitHub tools are read-only. `git push` to `https://github.com/altafino/govips.git` failed with `could not read Username for 'https://github.com'`. No write token was available to `POST /repos/davidbyttow/govips/forks` with `organization=altafino`. Upstream was not pushed to.

Branch `dev` is committed locally with `origin` set to `https://github.com/altafino/govips.git` and `upstream` set to `https://github.com/davidbyttow/govips.git`. After the repository exists and this environment can authenticate, `git push -u origin dev` publishes it. Do not push `dev` onto upstream `master`.

## Limits

- Codec libraries are Ubuntu 24.04's, not each project's newest upstream tarball. libvips itself is 8.19.0 in the pinned prefix.
- `cmd/vipsgen` is not covered by tests.
- 7680×4320 was not benchmarked.
- macOS was not executed on this machine.
- Goldens were not regenerated.

## Later

- Version-guard the generator so a newer libvips can add operations without breaking the 8.14/8.15 build, then regenerate.
- Decide whether to take #564 (WebP ICC) after reviewing the byte-level change.
- Add a `context` only if a new entry point can do it without changing existing signatures. libvips operations are synchronous; cancellation today is `Close` / process shutdown, not `context.Context`.
- Re-run `BenchmarkModern` with `-count=6` on a quiet machine before calling a small time delta real.
