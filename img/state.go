package img

import (
	"context"
	"io"

	"github.com/altafino/govips/v2/vips"
)

type operation interface {
	label() string
	random() bool
	apply(ec *execCtx) error
}

type identityOp interface {
	identity() bool
}

type geometry interface {
	operation
	current() geo
	withGeo(geo) operation
}

type execCtx struct {
	ctx      context.Context
	ref      *vips.ImageRef
	observer Observer
	limits   Limits
}

func (ec *execCtx) check() error {
	if ec == nil || ec.ctx == nil {
		return nil
	}
	select {
	case <-ec.ctx.Done():
		if ec.ref != nil {
			ec.ref.SetKill(true)
		}
		return wrap("cancel", ErrResourceLimit, ec.ctx.Err())
	default:
		return nil
	}
}

func (ec *execCtx) emit(stage, op string, err error) {
	if ec == nil || ec.observer == nil {
		return
	}
	ec.observer.OnEvent(Event{Stage: stage, Op: op, Err: err})
}

type geoKind int

const (
	geoFit geoKind = iota
	geoCover
	geoContain
	geoFill
	geoThumb
	geoResize
	geoResizeW
	geoResizeH
)

type geo struct {
	noEnlarge  bool
	noReduce   bool
	gravity    Gravity
	hasGravity bool
	focusX     float64
	focusY     float64
	hasFocus   bool
	kernel     Kernel
	hasKernel  bool
	bg         Color
	hasBG      bool
}

func (g geo) resample() vips.Kernel {
	if g.hasKernel {
		return g.kernel.vips()
	}
	return vips.KernelLanczos3
}

func (g geo) background() Color {
	if g.hasBG {
		return g.bg
	}
	return RGB(255, 255, 255)
}

func (g geo) focusPoint() (float64, float64) {
	if g.hasFocus {
		return g.focusX, g.focusY
	}
	if g.hasGravity {
		return g.gravity.focus()
	}
	return 0.5, 0.5
}

func (g geo) inherit(def geo) geo {
	if !g.noEnlarge {
		g.noEnlarge = def.noEnlarge
	}
	if !g.noReduce {
		g.noReduce = def.noReduce
	}
	if !g.hasGravity && def.hasGravity {
		g.gravity = def.gravity
		g.hasGravity = true
	}
	if !g.hasFocus && def.hasFocus {
		g.focusX, g.focusY = def.focusX, def.focusY
		g.hasFocus = true
	}
	if !g.hasKernel && def.hasKernel {
		g.kernel = def.kernel
		g.hasKernel = true
	}
	if !g.hasBG && def.hasBG {
		g.bg = def.bg
		g.hasBG = true
	}
	return g
}

type state struct {
	src            source
	branchName     string
	branchPath     string
	branchWriter   io.Writer
	ops            []operation
	err            error
	ctx            context.Context
	limits         Limits
	limitsSet      bool
	observer       Observer
	format         Format
	formatSet      bool
	quality        int
	lossless       bool
	effort         int
	nearLossless   bool
	bitdepth       int
	distance       float64
	original       bool
	formatOpts     any
	optimize       bool
	autoFormat     bool
	maxSize        int
	qmin           int
	qmax           int
	allowResize    bool
	defGeo         geo
	variants       []Branch
	variantWorkers int
	failFast       bool
	loop           int
	loopSet        bool
	delay          []int
}

func (st *state) fail(err error) {
	if st.err == nil && err != nil {
		st.err = err
	}
}

func (st state) clone() state {
	st.ops = append([]operation(nil), st.ops...)
	if st.delay != nil {
		st.delay = append([]int(nil), st.delay...)
	}
	if st.variants != nil {
		st.variants = append([]Branch(nil), st.variants...)
	}
	st.limits.AllowedInputs = append([]Format(nil), st.limits.AllowedInputs...)
	st.limits.AllowedOutputs = append([]Format(nil), st.limits.AllowedOutputs...)
	return st
}

func (st state) effectiveLimits() Limits {
	if !st.limitsSet {
		return DefaultLimits().effective()
	}
	return st.limits.effective()
}

type stream[T any] struct {
	st   state
	done func(state) T
}

func (s stream[T]) call(fn func(*state)) T {
	next := s.st.clone()
	fn(&next)
	if s.done == nil {
		var zero T
		return zero
	}
	return s.done(next)
}

func rewriteLastGeo(st *state, fn func(geo) geo) bool {
	n := len(st.ops)
	if n == 0 {
		return false
	}
	g, ok := st.ops[n-1].(geometry)
	if !ok {
		return false
	}
	st.ops[n-1] = g.withGeo(fn(g.current()))
	return true
}

func setFormat(st *state, f Format, quality int) {
	if quality != 0 && (quality < 1 || quality > 100) {
		st.fail(wrap("quality", ErrInvalidInput, errQuality(quality)))
		return
	}
	st.format = f
	st.formatSet = true
	st.original = false
	st.autoFormat = false
	if quality != 0 {
		st.quality = quality
	}
	st.formatOpts = nil
	st.lossless = false
}

func errQuality(q int) error {
	return &qualityError{q: q}
}

type qualityError struct{ q int }

func (e *qualityError) Error() string {
	return "quality must be from 1 to 100"
}
