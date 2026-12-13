package img

import (
	"context"
	"io"
	"os"
	"runtime"
	"sync"

	"github.com/altafino/govips/v2/vips"
)

// Branch is a named output of Variants. Construct one with Variant.
// Go cannot use the same name for the type and the constructor.
type Branch struct {
	stream[Branch]
	name   string
	path   string
	writer io.Writer
}

// branchDone rebuilds a Branch without allocating a closure per step.
func branchDone(st state) Branch {
	v := Branch{name: st.branchName, path: st.branchPath, writer: st.branchWriter}
	v.st = st
	v.done = branchDone
	return v
}

func newVariant(name string, st state, path string, w io.Writer) Branch {
	st.branchName = name
	st.branchPath = path
	st.branchWriter = w
	return branchDone(st)
}

// Variant starts a named branch. The name is required and must be unique
// inside one Variants call.
func Variant(name string) Branch {
	st := state{}
	if name == "" {
		st.fail(wrap("Variant", ErrInvalidPipeline, errString("name is empty")))
	}
	return newVariant(name, st, "", nil)
}

// ToFile writes this variant to path during Execute.
func (v Branch) ToFile(path string) Branch {
	return newVariant(v.name, v.st.clone(), path, nil)
}

// ToWriter writes this variant to w during Execute.
func (v Branch) ToWriter(w io.Writer) Branch {
	return newVariant(v.name, v.st.clone(), "", w)
}

func (im Image) executeVariants() ([]Result, error) {
	base, stats, err := im.render(im.st.ctx)
	if err != nil {
		return nil, err
	}
	defer base.Close()
	n := len(im.st.variants)
	results := make([]Result, n)
	workers := im.st.variantWorkers
	if workers < 1 {
		workers = 1
	}
	workers = capWorkers(workers)
	if workers == 1 || n == 1 {
		for i, v := range im.st.variants {
			results[i] = runVariant(im.st.ctx, base, im.st, v, stats)
			if im.st.failFast && results[i].Err != nil {
				return results, results[i].Err
			}
		}
		return results, variantSummary(results)
	}
	copies := make([]*vips.ImageRef, n)
	for i := range im.st.variants {
		cp, err := base.Copy()
		if err != nil {
			closeRefs(copies)
			return nil, wrap("variants", ErrDecodeFailed, err)
		}
		copies[i] = cp
	}
	ctx, cancel := context.WithCancel(contextOr(im.st.ctx))
	defer cancel()
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	failed := false
	for i, v := range im.st.variants {
		wg.Add(1)
		go func(i int, v Branch, ref *vips.ImageRef) {
			defer wg.Done()
			defer ref.Close()
			select {
			case <-ctx.Done():
				results[i] = Result{Name: v.name, Err: wrap("variants", ErrResourceLimit, ctx.Err())}
				return
			case sem <- struct{}{}:
			}
			defer func() { <-sem }()
			results[i] = runVariantRef(ctx, ref, im.st, v, stats)
			if results[i].Err != nil && im.st.failFast {
				mu.Lock()
				failed = true
				mu.Unlock()
				cancel()
			}
		}(i, v, copies[i])
	}
	wg.Wait()
	if failed && im.st.failFast {
		for _, res := range results {
			if res.Err != nil {
				return results, res.Err
			}
		}
	}
	return results, variantSummary(results)
}

func runVariant(ctx context.Context, base *vips.ImageRef, baseState state, v Branch, in Stats) Result {
	cp, err := base.Copy()
	if err != nil {
		return Result{Name: v.name, Err: wrap("variants", ErrDecodeFailed, err)}
	}
	defer cp.Close()
	return runVariantRef(ctx, cp, baseState, v, in)
}

func runVariantRef(ctx context.Context, ref *vips.ImageRef, baseState state, v Branch, in Stats) Result {
	ctx = contextOr(ctx)
	res := Result{Name: v.name, Path: v.path, Stats: in}
	res.Stats.Operations = append([]string(nil), in.Operations...)
	if err := ctx.Err(); err != nil {
		res.Err = wrap(v.name, ErrResourceLimit, err)
		return res
	}
	st := v.st.clone()
	if !st.formatSet && !st.autoFormat && !st.original {
		st.format = baseState.format
		st.formatSet = baseState.formatSet
		st.quality = baseState.quality
		st.lossless = baseState.lossless
		st.effort = baseState.effort
		st.original = baseState.original
		st.autoFormat = baseState.autoFormat
		st.formatOpts = baseState.formatOpts
	}
	if st.maxSize == 0 {
		st.maxSize = baseState.maxSize
	}
	st.optimize = st.optimize || baseState.optimize
	st.limits = baseState.limits
	st.limitsSet = baseState.limitsSet
	ec := &execCtx{ctx: ctx, ref: ref, limits: st.effectiveLimits()}
	comp := compile(source{}, st, false)
	for _, op := range comp.ops {
		if err := ec.check(); err != nil {
			res.Err = err
			return res
		}
		if err := op.apply(ec); err != nil {
			res.Err = err
			return res
		}
		res.Stats.Operations = append(res.Stats.Operations, op.label())
	}
	buf, err := encodeImage(ref, st, &res.Stats)
	if err != nil {
		res.Err = err
		return res
	}
	if v.path != "" {
		if err := os.WriteFile(v.path, buf, 0o644); err != nil {
			res.Err = wrap(v.name, ErrEncodeFailed, err)
			return res
		}
	}
	if v.writer != nil {
		if _, err := v.writer.Write(buf); err != nil {
			res.Err = wrap(v.name, ErrEncodeFailed, err)
			return res
		}
	}
	res.Bytes = buf
	return res
}

func variantSummary(results []Result) error {
	if len(results) == 0 {
		return wrap("variants", ErrInvalidPipeline, errString("no variants"))
	}
	for _, res := range results {
		if res.Err == nil {
			return nil
		}
	}
	return wrap("variants", ErrEncodeFailed, results[0].Err)
}

func contextOr(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func capWorkers(n int) int {
	conc := vips.Concurrency()
	if conc < 1 {
		conc = 1
	}
	max := runtime.GOMAXPROCS(0) / conc
	if max < 1 {
		max = 1
	}
	if n > max {
		return max
	}
	return n
}
