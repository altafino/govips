# Dependencies

Compared on 2026-12-12. "Before" is upstream `795218895ba39be0ec9e007b7f045031220436cc`. "After" is this fork on Go 1.27.5.

## Go

| | Before | After |
| --- | --- | --- |
| `go` line | 1.25.0 | 1.27.0 |
| toolchain | none (CI `^1.25`) | `go1.27.5` |
| Latest stable on https://go.dev/dl/ | 1.27.5 (also 1.26.12). No beta or RC used | same |

`go get -u -t ./...` and `go mod tidy` updated direct modules. `go mod verify` succeeded. No new direct dependency was added. No module moved to a new major version.

| Module | Before | After | Notes |
| --- | --- | --- | --- |
| `github.com/stretchr/testify` | v1.6.1 | v1.12.1 | Same v1 API used by the tests (`require` / `assert`) |
| `golang.org/x/image` | v0.41.0 | v0.49.0 | |
| `golang.org/x/net` | v0.55.0 | v0.65.0 | |
| `golang.org/x/text` | v0.37.0 | v0.45.0 | indirect |
| `go.yaml.in/yaml/v3` | — | v3.0.6 | indirect, pulled by testify v1.12 |
| `github.com/davecgh/go-spew` | v1.1.1 | removed | testify no longer needs it |
| `github.com/pmezard/go-difflib` | v1.0.0 | removed | same |
| `github.com/niemeyer/pretty` | v0.0.0-20200227124842-a10e7caefd8e | removed | was only required by `gopkg.in/check.v1` |
| `gopkg.in/check.v1` | v1.0.0-20200902074654-038fdea0a05b | removed | unused |
| `gopkg.in/yaml.v3` | v3.0.1 | removed | replaced by `go.yaml.in/yaml/v3` via testify |

`go list -m -u all` still reports newer versions that this module does not import, so they were not added as direct requirements:

- `github.com/stretchr/objx` v0.5.3, latest v0.8.0. Not imported. Testify v1.12 builds with v0.5.3.
- `golang.org/x/mod` v0.43.0, latest v0.44.0, and `golang.org/x/tools` v0.53.0, latest v0.54.0. Selected by the module graph of the toolchain's test dependencies, not by govips source.

`go fix ./...` rewrote a small amount of handwritten code to current idioms: `slices.ContainsFunc` in the generator, `maps.Copy` in `stats.go`, `strings.Cut`, integer `range`, and `sync.WaitGroup.Go`. Those changes were reviewed. `for range n` and `WaitGroup.Go` need Go 1.22 and 1.25, which 1.27 satisfies.

The generator now runs `go/format` on `generated.go`. The checked-in bindings were formatted with `gofmt` and were **not** regenerated. Regenerating against libvips 8.15.1 deleted operations the current files still contain (`Oklab2Oklch` and others). Those symbols link on 8.15.1, so the introspection walk on that version is a subset of the checked-in surface. Regenerating on 8.19 would add operations that 8.15 headers do not declare and would break the minimum build. Bindings stay as they are until a generator change can emit version-guarded ops.

## Native libraries

Two prefixes were used. Codec packages are Ubuntu 24.04's versions in both cases. libvips 8.19.0 was built from the upstream tarball (`sha256 a2eb91459bd12bbe25c5a76e186efb410f56291bec4b8939a40f80228c153464`) with Meson `-Ddeprecated=true -Dmodules=disabled`, installed to `/opt/vips-8.19`.

| Library | Distro (8.15 job) | Linked into the 8.19 build |
| --- | --- | --- |
| libvips | 8.15.1 | 8.19.0 |
| GLib | 2.80.0 | 2.80.0 |
| libjpeg-turbo | 2.1.5 | 2.1.5 |
| libpng | 1.6.43 | 1.6.43 |
| libwebp | 1.3.2 | 1.3.2 |
| libheif | 1.17.6 | 1.17.6 |
| libaom | 3.8.2 | 3.8.2 (encoder plugin `libheif-plugin-aomenc` installed for AVIF save) |
| libde265 | 1.0.15 | 1.0.15 |
| libtiff | 4.5.1 | 4.5.1 |
| libjxl | 0.7.0 | 0.7.0 (libvips 8.19 accepted it) |
| librsvg | 2.58.0 | 2.58.0 |
| Little CMS | 2.14 | 2.14 |
| poppler | 24.02.0 | 24.02.0 |
| cgif | 0.3.2 | 0.3.2 |
| highway | — | 1.0.7 |
| ImageMagick | 6.9.12 | 6.9.12 |
| OpenEXR | — | 3.1.5 |
| libspng | distro, via libvips package | not used; 8.19 build uses libpng |

Not found on this machine, so the 8.19 build disabled them: libuhdr, libraw, pdfium, nifti. PDF still loads through poppler. AVIF/HEIC encode needs the libheif plugins (`aomenc`, `x265`), which are separate Ubuntu packages from `libvips-dev`.

Building every codec from its own upstream latest was not done. The reproducible environment is "libvips 8.19.0 plus Ubuntu 24.04's stable codecs", which is what `scripts/install-libvips.sh` and the `Dockerfile` implement. Minimum supported libvips remains 8.14+, matching the README. The runtime check in `Startup` still rejects anything older than 8.10.
