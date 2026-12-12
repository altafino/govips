package img

import (
	"math"
	"os"

	"github.com/altafino/govips/v2/vips"
)

type markSpec struct {
	path       string
	text       string
	font       string
	color      Color
	opacity    float64
	gravity    Gravity
	hasGravity bool
	x, y       int
	absolute   bool
	relative   bool
	rx, ry     float64
	margin     int
	tile       bool
	blend      Blend
}

// Watermark is an overlay configured before it is attached to a pipeline.
type Watermark struct {
	spec markSpec
	err  error
}

// ImageWatermark loads a still image from path when the pipeline runs.
func ImageWatermark(path string) Watermark {
	w := Watermark{spec: markSpec{path: path, opacity: 1, blend: BlendOver}}
	if path == "" {
		w.err = wrap("watermark", ErrInvalidInput, errString("empty watermark path"))
	}
	return w
}

// TextWatermark draws text. The default font is "sans 32" and the default color is white.
func TextWatermark(text string) Watermark {
	w := Watermark{spec: markSpec{text: text, font: "sans 32", color: RGB(255, 255, 255), opacity: 1, blend: BlendOver}}
	if text == "" {
		w.err = wrap("watermark", ErrInvalidInput, errString("empty watermark text"))
	}
	return w
}

// Position anchors the mark. The default is the centre.
func (w Watermark) Position(g Gravity) Watermark {
	w.spec.gravity = g
	w.spec.hasGravity = true
	w.spec.absolute = false
	w.spec.relative = false
	return w
}

// Opacity is in the range 0..1. 1 is opaque.
func (w Watermark) Opacity(v float64) Watermark {
	if v < 0 || v > 1 || math.IsNaN(v) {
		w.err = wrap("watermark", ErrInvalidInput, errString("opacity must be from 0 to 1"))
		return w
	}
	w.spec.opacity = v
	return w
}

// Margin insets the anchor by pixels on each side.
func (w Watermark) Margin(px int) Watermark {
	if px < 0 {
		w.err = wrap("watermark", ErrInvalidInput, errString("margin must be >= 0"))
		return w
	}
	w.spec.margin = px
	return w
}

// At places the mark at absolute pixel coordinates.
func (w Watermark) At(x, y int) Watermark {
	w.spec.x, w.spec.y = x, y
	w.spec.absolute = true
	w.spec.relative = false
	return w
}

// Relative places the mark at fractions of the base size, each in 0..1.
func (w Watermark) Relative(x, y float64) Watermark {
	if x < 0 || x > 1 || y < 0 || y > 1 {
		w.err = wrap("watermark", ErrInvalidInput, errString("relative position must be from 0 to 1"))
		return w
	}
	w.spec.rx, w.spec.ry = x, y
	w.spec.relative = true
	w.spec.absolute = false
	return w
}

// Tile repeats the mark across the base.
func (w Watermark) Tile() Watermark {
	w.spec.tile = true
	return w
}

// Blend selects the compositing mode. The default is source-over.
func (w Watermark) Blend(mode Blend) Watermark {
	w.spec.blend = mode
	return w
}

// Font sets the Pango font description used for text.
func (w Watermark) Font(font string) Watermark {
	if font == "" {
		w.err = wrap("watermark", ErrInvalidInput, errString("empty font"))
		return w
	}
	w.spec.font = font
	return w
}

// Color sets the text color.
func (w Watermark) Color(c Color) Watermark {
	w.spec.color = c
	return w
}

func applyWatermark(ec *execCtx, spec markSpec) error {
	if spec.opacity == 0 {
		return nil
	}
	var over *vips.ImageRef
	var err error
	if spec.text != "" {
		over, err = vips.Text(&vips.TextParams{Text: spec.text, Font: spec.font, RGBA: true})
		if err != nil {
			return wrap("watermark", ErrInvalidInput, err)
		}
		if err := recolorText(over, spec.color); err != nil {
			over.Close()
			return err
		}
	} else {
		info, statErr := os.Stat(spec.path)
		if statErr != nil {
			return wrap("watermark", ErrInvalidInput, statErr)
		}
		if info.Size() > ec.limits.MaxInputBytes {
			return wrap("watermark", ErrImageTooLarge, errString("watermark exceeds MaxInputBytes"))
		}
		over, err = vips.NewImageFromFile(spec.path)
		if err != nil {
			return wrap("watermark", ErrDecodeFailed, err)
		}
	}
	defer over.Close()
	if spec.opacity < 1 {
		if err := scaleOpacity(over, spec.opacity); err != nil {
			return err
		}
	}
	if spec.tile {
		bw, bh, _ := frameSize(ec.ref)
		ow, oh, _ := frameSize(over)
		if ow < 1 || oh < 1 {
			return wrap("watermark", ErrInvalidDimensions, errString("empty watermark"))
		}
		across := (bw + ow - 1) / ow
		down := (bh + oh - 1) / oh
		if across < 1 {
			across = 1
		}
		if down < 1 {
			down = 1
		}
		if err := over.Replicate(across, down); err != nil {
			return wrap("watermark", ErrInvalidDimensions, err)
		}
		if err := over.ExtractArea(0, 0, bw, bh); err != nil {
			return wrap("watermark", ErrInvalidDimensions, err)
		}
		if err := ec.ref.Composite(over, spec.blend.vips(), 0, 0); err != nil {
			return wrap("watermark", ErrInvalidInput, err)
		}
		return nil
	}
	x, y := markOrigin(ec.ref, over, spec)
	if err := ec.ref.Composite(over, spec.blend.vips(), x, y); err != nil {
		return wrap("watermark", ErrInvalidInput, err)
	}
	return nil
}

func markOrigin(base, over *vips.ImageRef, spec markSpec) (int, int) {
	bw, bh, _ := frameSize(base)
	ow, oh, _ := frameSize(over)
	if spec.absolute {
		return spec.x, spec.y
	}
	if spec.relative {
		return int(math.Round(spec.rx * float64(bw))), int(math.Round(spec.ry * float64(bh)))
	}
	g := Center
	if spec.hasGravity {
		g = spec.gravity
	}
	fx, fy := g.focus()
	innerW := bw - 2*spec.margin
	innerH := bh - 2*spec.margin
	if innerW < 1 {
		innerW = bw
	}
	if innerH < 1 {
		innerH = bh
	}
	x := spec.margin + int(math.Round(fx*float64(innerW-ow)))
	y := spec.margin + int(math.Round(fy*float64(innerH-oh)))
	return x, y
}

func recolorText(ref *vips.ImageRef, c Color) error {
	if !ref.HasAlpha() {
		if err := ref.AddAlpha(); err != nil {
			return wrap("watermark", ErrInvalidInput, err)
		}
	}
	bands := ref.Bands()
	a := make([]float64, bands)
	b := make([]float64, bands)
	comps := []float64{float64(c.R), float64(c.G), float64(c.B)}
	for i := 0; i < bands-1 && i < len(comps); i++ {
		b[i] = comps[i]
	}
	a[bands-1] = 1
	if err := ref.Linear(a, b); err != nil {
		return wrap("watermark", ErrInvalidInput, err)
	}
	return nil
}

func scaleOpacity(ref *vips.ImageRef, opacity float64) error {
	if !ref.HasAlpha() {
		if err := ref.AddAlpha(); err != nil {
			return wrap("watermark", ErrInvalidInput, err)
		}
	}
	bands := ref.Bands()
	a := make([]float64, bands)
	b := make([]float64, bands)
	for i := 0; i < bands-1; i++ {
		a[i] = 1
	}
	a[bands-1] = opacity
	if err := ref.Linear(a, b); err != nil {
		return wrap("watermark", ErrInvalidInput, err)
	}
	return nil
}
