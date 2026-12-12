# Baseline

Recorded before the modernization edits, on the upstream commit that `dev` starts from.

| Item | Value |
| --- | --- |
| Upstream | https://github.com/davidbyttow/govips |
| Commit | `795218895ba39be0ec9e007b7f045031220436cc` |
| Subject | Keep animated frames intact in Flip, Rotate 180, Zoom and Resize (#558) |
| Date | 2026-10-16 11:48:35 -0400 |
| Default branch | `master` (only remote branch; latest tag `v2.20.0`) |
| Module at measurement | `github.com/davidbyttow/govips/v2` (single module; examples are packages in it). The fork module path is now `github.com/altafino/govips/v2`. |
| Declared Go | `go 1.25.0` in `go.mod`. CI used `^1.25` |
| Go used to measure | `go1.27.5 linux/amd64`. Go 1.25 is not the current stable release on https://go.dev/dl/ (stable lines published that day: 1.27.5 and 1.26.12). The unmodified tree was executed with 1.27.5 so later comparisons use the same compiler |
| libvips | 8.15.1 (Ubuntu 24.04 `libvips-dev` 8.15.1-1.1build4), the library CI installs with `apt-get` |
| Host | Linux amd64, 4 CPUs |

## Layout

- `vips/` — library, cgo, and tests. Generated files are `generated.{go,c,h}` from `cmd/vipsgen`.
- `cmd/vipsgen/` — binding generator. Not a separate module.
- `examples/` — example programs and small benchmarks in the same module.
- `resources/` — fixtures and golden files.
- `.github/workflows/build.yml` — one Ubuntu job: checkout, Go `^1.25`, `libvips-dev`, `go build`, `go test`.

Direct `go.mod` requirements before the upgrade: `testify v1.6.1`, `golang.org/x/image v0.41.0`, `golang.org/x/net v0.55.0`, with `golang.org/x/text v0.37.0` indirect.

## Build and tests

`go test -count=1 -coverprofile=coverage.out ./...` on the unmodified tree:

| Package | Result |
| --- | --- |
| `vips` | pass, 46.9s, 51.9% statements (includes generated code) |
| `vips/mem_tests` | pass |
| `examples/image`, `examples/logging`, `examples/thumbnail` | pass, no tests to run |
| `cmd/vipsgen`, `examples/jpeg`, `examples/tiff` | no tests |

`go vet ./...` was not run as a separate baseline step. The package tests compiled, so the tree built.

Individual pass/fail/skip counts were not collected on that run (the command did not use `-json`). No package failed.

Coverage of handwritten files under `vips/` (generated files and `cmd/vipsgen` excluded): **1973/2344 statements, 84.2%**. Generated statements: **372/2177, 17.1%**.

## Benchmarks

`BenchmarkModern*` was added on top of the unmodified library and run with `-count=3 -benchtime=100ms` before dependency or behavior edits. AVIF encode did not run: Ubuntu's libheif had `aomdec` but not `aomenc`, and `ExportAvif` returned `heifsave: Unsupported compression`. The numbers are in `docs/modernization/benchmarks.md`.

## Pre-existing issues (not caused by this work)

Open upstream items reviewed before editing:

- **#565** — `FailOnError=true` no longer rejects a truncated PNG during thumbnail load on libvips 8.19, because thumbnail forwards its default `fail_on` (`NONE`) after the legacy `fail=` option string. Confirmed with a small C program against 8.19.0: `fail_on=WARNING` makes the later pixel write fail; the default accepts the image. Fixed in this fork.
- **#564 / #559 / #560** — `ExportWebp` ICC handling. Not merged. It changes export bytes and is a separate behavior change.
- **#567, #566, #563, #562** — open feature pull requests (HEIF encoder selection, direct file load, operation blocking, `SaveVips`). Not merged. This pass does not add features.

Known skips already in the suite, still skipped after the upgrade on libvips 8.15.1: `TestImage_AutoRotate_0`, `TestImageRef_WebP__TargetSize` (needs libvips 8.17.4+), `TestImageRef_CorruptedJPEG`, and BMP/PSD sub-format cases that depend on how the build reports Magick. They call `t.Skip` on purpose.

`go test -race` on the unmodified logging path races: `LoggingSettings` writes the handler function while finalizers call `govipsLog`. That showed up once `-race` was added to the suite. It is fixed in this fork.
