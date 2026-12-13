package img

import (
	"image"
	"io"

	"github.com/altafino/govips/v2/vips"
)

// Pipeline is a reusable operation list with no source.
// FromBytes and the other From methods copy the list into an Image.
// The template itself is not modified and has no image state.
type Pipeline struct {
	stream[Pipeline]
}

// pipelineDone rebuilds a Pipeline without allocating a closure per step.
func pipelineDone(st state) Pipeline {
	p := Pipeline{}
	p.st = st
	p.done = pipelineDone
	return p
}

func newPipeline(st state) Pipeline { return pipelineDone(st) }

// NewPipeline returns an empty reusable pipeline.
func NewPipeline() Pipeline { return newPipeline(state{}) }

// Clone returns a value copy of the pipeline.
func (p Pipeline) Clone() Pipeline { return newPipeline(p.st.clone()) }

// Append returns a pipeline with other's operations after p.
// When both set an output format, other wins.
func (p Pipeline) Append(other Pipeline) Pipeline {
	st := p.st.clone()
	ost := other.st.clone()
	st.ops = append(st.ops, ost.ops...)
	if ost.err != nil {
		st.fail(ost.err)
	}
	if ost.formatSet || ost.original || ost.autoFormat {
		st.format = ost.format
		st.formatSet = ost.formatSet
		st.quality = ost.quality
		st.lossless = ost.lossless
		st.effort = ost.effort
		st.nearLossless = ost.nearLossless
		st.bitdepth = ost.bitdepth
		st.distance = ost.distance
		st.original = ost.original
		st.formatOpts = ost.formatOpts
		st.autoFormat = ost.autoFormat
	}
	if ost.optimize {
		st.optimize = true
	}
	if ost.maxSize > 0 {
		st.maxSize = ost.maxSize
	}
	if ost.qmin > 0 {
		st.qmin, st.qmax = ost.qmin, ost.qmax
	}
	if ost.allowResize {
		st.allowResize = true
	}
	if ost.limitsSet {
		st.limits = ost.limits
		st.limitsSet = true
	}
	return newPipeline(st)
}

// Validate returns the first configuration error, or nil.
func (p Pipeline) Validate() error { return p.st.err }

// Explain describes the template. The decoder is unknown until a source is bound.
func (p Pipeline) Explain() (Plan, error) {
	if p.st.err != nil {
		return Plan{}, p.st.err
	}
	return compile(source{}, p.st, true).plan(source{}, p.st), nil
}

// EffectiveLimits returns the limits stored on the template.
func (p Pipeline) EffectiveLimits() Limits { return p.st.effectiveLimits() }

// FromBytes binds data to a copy of the pipeline.
func (p Pipeline) FromBytes(data []byte) Image {
	im := FromBytes(data)
	return newImage(im.st.src, mergeTemplate(p.st, im.st))
}

// FromFile binds a path to a copy of the pipeline.
func (p Pipeline) FromFile(path string) Image {
	im := FromFile(path)
	return newImage(im.st.src, mergeTemplate(p.st, im.st))
}

// FromReader binds a reader to a copy of the pipeline.
func (p Pipeline) FromReader(r io.Reader) Image {
	im := FromReader(r)
	return newImage(im.st.src, mergeTemplate(p.st, im.st))
}

// FromImage binds a Go image to a copy of the pipeline.
func (p Pipeline) FromImage(im image.Image) Image {
	got := FromImage(im)
	return newImage(got.st.src, mergeTemplate(p.st, got.st))
}

// FromBase64 binds decoded base64 to a copy of the pipeline.
func (p Pipeline) FromBase64(s string) Image {
	im := FromBase64(s)
	return newImage(im.st.src, mergeTemplate(p.st, im.st))
}

// FromVips binds an ImageRef to a copy of the pipeline.
// The caller's reference is not closed.
func (p Pipeline) FromVips(ref *vips.ImageRef) Image {
	im := FromVips(ref)
	return newImage(im.st.src, mergeTemplate(p.st, im.st))
}

func mergeTemplate(template, bound state) state {
	st := template.clone()
	if bound.err != nil {
		st.fail(bound.err)
	}
	return st
}
