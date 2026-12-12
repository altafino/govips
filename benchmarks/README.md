# Benchmarks

`img/bench_test.go` compares the high-level API with the same operation on `vips` directly. Run it from the repository root:

```bash
go test -bench=BenchmarkThumbnail -benchmem -count=5 ./img/
```

The numbers in `docs/phase-2/final-report.md` are copied from a run on this machine. They are not targets that were edited after the fact.

External tools are optional and are not module dependencies:

- `disintegration/imaging`, `h2non/bimg`, and `cshum/vipsgen` need their own modules. This repository does not vendor them.
- Sharp needs a Node install and `npm install sharp`.

If a tool is not installed, leave it out of the report. Do not invent a timing.
