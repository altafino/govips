package img

import (
	"encoding/binary"
	stdimage "image"
	stdcolor "image/color"
	"math"

	"github.com/altafino/govips/v2/vips"
)

type boxOp struct {
	kind      geoKind
	w, h      int
	g         geo
	attention bool
}

func (o boxOp) label() string {
	names := [...]string{"fit", "cover", "contain", "fill", "thumbnail", "resize", "resize-width", "resize-height"}
	if int(o.kind) < len(names) {
		return names[o.kind]
	}
	return "resize"
}
func (o boxOp) random() bool            { return o.attention || o.g.hasFocus }
func (o boxOp) current() geo            { return o.g }
func (o boxOp) withGeo(g geo) operation { o.g = g; return o }
func (o boxOp) identity() bool {
	return false
}

func (o boxOp) apply(ec *execCtx) error {
	if o.attention {
		return coverAttention(ec.ref, o.w, o.h, o.g)
	}
	switch o.kind {
	case geoResizeW:
		return scaleTo(ec.ref, o.w, 0, o.g, false)
	case geoResizeH:
		return scaleTo(ec.ref, 0, o.h, o.g, false)
	case geoResize:
		if o.w == 0 || o.h == 0 {
			return scaleTo(ec.ref, o.w, o.h, o.g, false)
		}
		return scaleTo(ec.ref, o.w, o.h, o.g, true)
	case geoFit:
		return scaleTo(ec.ref, o.w, o.h, o.g, true)
	case geoThumb:
		g := o.g
		g.noEnlarge = true
		return scaleTo(ec.ref, o.w, o.h, g, true)
	case geoFill:
		return fillTo(ec.ref, o.w, o.h, o.g)
	case geoCover:
		return coverTo(ec.ref, o.w, o.h, o.g)
	case geoContain:
		if err := scaleTo(ec.ref, o.w, o.h, o.g, true); err != nil {
			return err
		}
		return padCanvas(ec.ref, o.w, o.h, o.g)
	default:
		return wrap(o.label(), ErrUnsupportedOperation, nil)
	}
}

type cropOp struct{ left, top, w, h int }

func (o cropOp) label() string { return "crop" }
func (o cropOp) random() bool  { return false }
func (o cropOp) apply(ec *execCtx) error {
	fw, fh, _ := frameSize(ec.ref)
	if o.left < 0 || o.top < 0 || o.w < 1 || o.h < 1 || o.left+o.w > fw || o.top+o.h > fh {
		return wrap("crop", ErrInvalidDimensions, errString("crop is outside the frame"))
	}
	if err := ec.ref.ExtractArea(o.left, o.top, o.w, o.h); err != nil {
		return wrap("crop", ErrInvalidDimensions, err)
	}
	return nil
}

type smartOp struct{}

func (o smartOp) label() string { return "smart-crop" }
func (o smartOp) random() bool  { return true }
func (o smartOp) apply(ec *execCtx) error {
	fw, fh, _ := frameSize(ec.ref)
	side := fw
	if fh < side {
		side = fh
	}
	if side < 1 {
		return wrap("smart-crop", ErrInvalidDimensions, errString("empty image"))
	}
	return coverAttention(ec.ref, side, side, geo{})
}

type padOp struct {
	px int
	g  geo
}

func (o padOp) label() string { return "pad" }
func (o padOp) random() bool  { return false }
func (o padOp) apply(ec *execCtx) error {
	fw, fh, _ := frameSize(ec.ref)
	bg := o.g.background().vipsRGBA()
	if err := ec.ref.EmbedBackgroundRGBA(o.px, o.px, fw+2*o.px, fh+2*o.px, bg); err != nil {
		return wrap("pad", ErrInvalidDimensions, err)
	}
	return nil
}

type extendOp struct {
	w, h int
	g    geo
}

func (o extendOp) label() string { return "extend" }
func (o extendOp) random() bool  { return false }
func (o extendOp) apply(ec *execCtx) error {
	return padCanvas(ec.ref, o.w, o.h, o.g)
}

type trimOp struct {
	threshold float64
	g         geo
}

func (o trimOp) label() string { return "trim" }
func (o trimOp) random() bool  { return true }
func (o trimOp) apply(ec *execCtx) error {
	bg := o.g.background().vipsRGB()
	left, top, w, h, err := ec.ref.FindTrim(o.threshold, bg)
	if err != nil {
		return wrap("trim", ErrInvalidDimensions, err)
	}
	if w < 1 || h < 1 {
		return wrap("trim", ErrInvalidDimensions, errString("trim removed the image"))
	}
	if err := ec.ref.ExtractArea(left, top, w, h); err != nil {
		return wrap("trim", ErrInvalidDimensions, err)
	}
	return nil
}

type scaleOp struct {
	factor float64
	g      geo
}

func (o scaleOp) label() string  { return "scale" }
func (o scaleOp) random() bool   { return false }
func (o scaleOp) identity() bool { return math.Abs(o.factor-1) < 1e-9 }
func (o scaleOp) apply(ec *execCtx) error {
	s := limitScale(o.factor, o.g)
	if math.Abs(s-1) < 1e-9 {
		return nil
	}
	if err := ec.ref.ResizeWithVScale(s, s, o.g.resample()); err != nil {
		return wrap("scale", ErrInvalidDimensions, err)
	}
	return nil
}

type zoomOp struct{ x, y int }

func (o zoomOp) label() string  { return "zoom" }
func (o zoomOp) random() bool   { return false }
func (o zoomOp) identity() bool { return o.x == 1 && o.y == 1 }
func (o zoomOp) apply(ec *execCtx) error {
	if err := ec.ref.Zoom(o.x, o.y); err != nil {
		return wrap("zoom", ErrInvalidDimensions, err)
	}
	return nil
}

type rotateOp struct {
	deg float64
	g   geo
}

func (o rotateOp) label() string { return "rotate" }
func (o rotateOp) random() bool  { return false }
func (o rotateOp) identity() bool {
	d := normDeg(o.deg)
	return d == 0
}
func (o rotateOp) apply(ec *execCtx) error {
	d := normDeg(o.deg)
	var err error
	switch d {
	case 0:
		return nil
	case 90:
		err = ec.ref.Rotate(vips.Angle90)
	case 180:
		err = ec.ref.Rotate(vips.Angle180)
	case 270:
		err = ec.ref.Rotate(vips.Angle270)
	default:
		bg := o.g.background().vipsRGBA()
		err = ec.ref.Similarity(1, d, bg, 0, 0, 0, 0)
	}
	if err != nil {
		return wrap("rotate", ErrInvalidDimensions, err)
	}
	return nil
}

type flipOp struct{ dir string }

func (o flipOp) label() string { return o.dir }
func (o flipOp) random() bool  { return false }
func (o flipOp) apply(ec *execCtx) error {
	switch o.dir {
	case "flip":
		if err := ec.ref.Flip(vips.DirectionVertical); err != nil {
			return wrap("flip", ErrInvalidDimensions, err)
		}
	case "flop":
		if err := ec.ref.Flip(vips.DirectionHorizontal); err != nil {
			return wrap("flop", ErrInvalidDimensions, err)
		}
	case "transpose":
		if err := ec.ref.Rotate(vips.Angle90); err != nil {
			return wrap("transpose", ErrInvalidDimensions, err)
		}
		if err := ec.ref.Flip(vips.DirectionHorizontal); err != nil {
			return wrap("transpose", ErrInvalidDimensions, err)
		}
	default:
		return wrap(o.dir, ErrUnsupportedOperation, nil)
	}
	return nil
}

type orientOp struct{}

func (o orientOp) label() string { return "auto-orient" }
func (o orientOp) random() bool  { return false }
func (o orientOp) apply(ec *execCtx) error {
	if err := ec.ref.AutoRotate(); err != nil {
		return wrap("auto-orient", ErrDecodeFailed, err)
	}
	if err := ec.ref.RemoveOrientation(); err != nil {
		return wrap("auto-orient", ErrDecodeFailed, err)
	}
	return nil
}

type scalarOp struct {
	kind string
	v    float64
}

func (o scalarOp) label() string { return o.kind }
func (o scalarOp) random() bool  { return false }
func (o scalarOp) identity() bool {
	switch o.kind {
	case "brightness", "contrast", "saturation", "gamma":
		return o.v == 1
	case "hue", "exposure":
		return o.v == 0
	default:
		return false
	}
}
func (o scalarOp) apply(ec *execCtx) error {
	switch o.kind {
	case "brightness":
		if err := ec.ref.Modulate(o.v, 1, 0); err != nil {
			return wrap("brightness", ErrInvalidInput, err)
		}
	case "saturation":
		if err := ec.ref.Modulate(1, o.v, 0); err != nil {
			return wrap("saturation", ErrInvalidInput, err)
		}
	case "hue":
		if err := ec.ref.Modulate(1, 1, o.v); err != nil {
			return wrap("hue", ErrInvalidInput, err)
		}
	case "gamma":
		if err := ec.ref.Gamma(o.v); err != nil {
			return wrap("gamma", ErrInvalidInput, err)
		}
	case "contrast":
		if err := applyContrast(ec.ref, o.v); err != nil {
			return wrap("contrast", ErrInvalidInput, err)
		}
	case "exposure":
		if err := applyExposure(ec.ref, o.v); err != nil {
			return wrap("exposure", ErrInvalidInput, err)
		}
	case "threshold":
		if err := ec.ref.Threshold(o.v); err != nil {
			return wrap("threshold", ErrInvalidInput, err)
		}
	default:
		return wrap(o.kind, ErrUnsupportedOperation, nil)
	}
	return nil
}

type tintOp struct {
	color  Color
	amount float64
}

func (o tintOp) label() string { return "tint" }
func (o tintOp) random() bool  { return false }
func (o tintOp) apply(ec *execCtx) error {
	bands := ec.ref.Bands()
	alpha := 0
	if ec.ref.HasAlpha() {
		alpha = 1
	}
	a := make([]float64, bands)
	b := make([]float64, bands)
	comps := []float64{float64(o.color.R), float64(o.color.G), float64(o.color.B)}
	for i := 0; i < bands-alpha; i++ {
		a[i] = 1 - o.amount
		b[i] = o.amount * comps[i%len(comps)]
	}
	if alpha == 1 {
		a[bands-1] = 1
	}
	if err := ec.ref.Linear(a, b); err != nil {
		return wrap("tint", ErrInvalidInput, err)
	}
	return nil
}

type namedOp struct{ name string }

func (o namedOp) label() string { return o.name }
func (o namedOp) random() bool  { return false }
func (o namedOp) apply(ec *execCtx) error {
	switch o.name {
	case "normalize":
		if err := ec.ref.HistogramNormalise(); err != nil {
			return wrap("normalize", ErrInvalidInput, err)
		}
	case "invert":
		if err := ec.ref.Invert(); err != nil {
			return wrap("invert", ErrInvalidInput, err)
		}
	case "edges":
		if err := ec.ref.Sobel(); err != nil {
			return wrap("edges", ErrInvalidInput, err)
		}
	case "alpha":
		if err := ec.ref.AddAlpha(); err != nil {
			return wrap("alpha", ErrInvalidInput, err)
		}
	case "extract-alpha":
		if !ec.ref.HasAlpha() {
			return wrap("extract-alpha", ErrUnsupportedOperation, errString("image has no alpha"))
		}
		if err := ec.ref.ExtractBand(ec.ref.Bands()-1, 1); err != nil {
			return wrap("extract-alpha", ErrInvalidInput, err)
		}
	default:
		return wrap(o.name, ErrUnsupportedOperation, nil)
	}
	return nil
}

type blurOp struct{ sigma float64 }

func (o blurOp) label() string { return "blur" }
func (o blurOp) random() bool  { return false }
func (o blurOp) apply(ec *execCtx) error {
	if err := ec.ref.GaussianBlur(o.sigma); err != nil {
		return wrap("blur", ErrInvalidInput, err)
	}
	return nil
}

type sharpenOp struct{ sigma float64 }

func (o sharpenOp) label() string { return "sharpen" }
func (o sharpenOp) random() bool  { return false }
func (o sharpenOp) apply(ec *execCtx) error {
	if err := ec.ref.Sharpen(o.sigma, 1, 2); err != nil {
		return wrap("sharpen", ErrInvalidInput, err)
	}
	return nil
}

type medianOp struct{ size int }

func (o medianOp) label() string { return "median" }
func (o medianOp) random() bool  { return true }
func (o medianOp) apply(ec *execCtx) error {
	index := (o.size*o.size - 1) / 2
	if err := ec.ref.Rank(o.size, o.size, index); err != nil {
		return wrap("median", ErrInvalidInput, err)
	}
	return nil
}

type noiseOp struct{ sigma float64 }

func (o noiseOp) label() string { return "reduce-noise" }
func (o noiseOp) random() bool  { return true }
func (o noiseOp) apply(ec *execCtx) error {
	if o.sigma <= 2 {
		if err := ec.ref.Rank(3, 3, 4); err != nil {
			return wrap("reduce-noise", ErrInvalidInput, err)
		}
		return nil
	}
	if err := ec.ref.GaussianBlur(math.Min(o.sigma*0.4, 3)); err != nil {
		return wrap("reduce-noise", ErrInvalidInput, err)
	}
	return nil
}

type pixelOp struct{ factor float64 }

func (o pixelOp) label() string { return "pixelate" }
func (o pixelOp) random() bool  { return false }
func (o pixelOp) apply(ec *execCtx) error {
	if err := vips.Pixelate(ec.ref, o.factor); err != nil {
		return wrap("pixelate", ErrInvalidInput, err)
	}
	return nil
}

type convOp struct{ k [][]float64 }

func (o convOp) label() string { return "convolve" }
func (o convOp) random() bool  { return true }
func (o convOp) apply(ec *execCtx) error {
	if err := ec.ref.Convolve(o.k); err != nil {
		return wrap("convolve", ErrInvalidInput, err)
	}
	return nil
}

type affineOp struct {
	m []float64
	g geo
}

func (o affineOp) label() string { return "affine" }
func (o affineOp) random() bool  { return true }
func (o affineOp) apply(ec *execCtx) error {
	bg := o.g.background().vipsRGB()
	if err := ec.ref.Affine(o.m, bg); err != nil {
		return wrap("affine", ErrInvalidInput, err)
	}
	return nil
}

type perspOp struct {
	w, h int
	src  [4]Point
}

func (o perspOp) label() string { return "perspective" }
func (o perspOp) random() bool  { return true }
func (o perspOp) apply(ec *execCtx) error {
	if int64(o.w)*int64(o.h) > 16_000_000 {
		return wrap("perspective", ErrImageTooLarge, errString("perspective is limited to 16 megapixels"))
	}
	dst := [4]Point{{0, 0}, {float64(o.w), 0}, {float64(o.w), float64(o.h)}, {0, float64(o.h)}}
	h, err := homography(dst, o.src)
	if err != nil {
		return wrap("perspective", ErrInvalidInput, err)
	}
	buf := make([]byte, o.w*o.h*2*8)
	for y := 0; y < o.h; y++ {
		for x := 0; x < o.w; x++ {
			sx, sy := applyHomography(h, float64(x), float64(y))
			off := (y*o.w + x) * 16
			binary.LittleEndian.PutUint64(buf[off:], math.Float64bits(sx))
			binary.LittleEndian.PutUint64(buf[off+8:], math.Float64bits(sy))
		}
	}
	index, err := vips.NewImageFromMemory(buf, o.w, o.h, 2, vips.BandFormatDouble, vips.InterpretationMultiband)
	if err != nil {
		return wrap("perspective", ErrInvalidInput, err)
	}
	defer index.Close()
	if err := ec.ref.Mapim(index); err != nil {
		return wrap("perspective", ErrInvalidInput, err)
	}
	return nil
}

type knockoutOp struct {
	color Color
	tol   float64
}

func (o knockoutOp) label() string { return "remove-background" }
func (o knockoutOp) random() bool  { return true }
func (o knockoutOp) apply(ec *execCtx) error {
	src, err := ec.ref.ToGoImage()
	if err != nil {
		return wrap("remove-background", ErrDecodeFailed, err)
	}
	b := src.Bounds()
	dst := stdimage.NewNRGBA(b)
	tol2 := o.tol * o.tol
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := stdcolor.NRGBAModel.Convert(src.At(x, y)).(stdcolor.NRGBA)
			dr := float64(c.R) - float64(o.color.R)
			dg := float64(c.G) - float64(o.color.G)
			db := float64(c.B) - float64(o.color.B)
			if dr*dr+dg*dg+db*db <= tol2 {
				c.A = 0
			}
			dst.SetNRGBA(x, y, c)
		}
	}
	next, err := vips.NewImageFromGoImage(dst)
	if err != nil {
		return wrap("remove-background", ErrDecodeFailed, err)
	}
	ec.ref.Adopt(next)
	return nil
}

type flattenOp struct{ color Color }

func (o flattenOp) label() string { return "flatten" }
func (o flattenOp) random() bool  { return false }
func (o flattenOp) apply(ec *execCtx) error {
	if err := ec.ref.Flatten(o.color.vipsRGB()); err != nil {
		return wrap("flatten", ErrInvalidInput, err)
	}
	return nil
}

type colorspaceOp struct {
	space   string
	profile string
}

func (o colorspaceOp) label() string {
	if o.space == "icc" {
		return "convert-icc"
	}
	return o.space
}
func (o colorspaceOp) random() bool { return false }
func (o colorspaceOp) apply(ec *execCtx) error {
	var space vips.Interpretation
	switch o.space {
	case "rgb", "srgb":
		// libvips has no colourspace route from sRGB to the separate RGB tag.
		// RGB() and SRGB() both land on sRGB, which is the 8-bit RGB path.
		space = vips.InterpretationSRGB
	case "cmyk":
		space = vips.InterpretationCMYK
	case "bw":
		space = vips.InterpretationBW
	case "lab":
		space = vips.InterpretationLAB
	case "icc":
		if err := ec.ref.TransformICCProfile(o.profile); err != nil {
			return wrap("convert-icc", ErrInvalidInput, err)
		}
		return nil
	case "remove-icc":
		if err := ec.ref.RemoveICCProfile(); err != nil {
			return wrap("remove-profile", ErrInvalidInput, err)
		}
		return nil
	default:
		return wrap(o.space, ErrUnsupportedOperation, nil)
	}
	if err := ec.ref.ToColorSpace(space); err != nil {
		return wrap(o.space, ErrUnsupportedOperation, err)
	}
	return nil
}

type metaOp struct{ kind string }

func (o metaOp) label() string { return "metadata-" + o.kind }
func (o metaOp) random() bool  { return false }
func (o metaOp) apply(ec *execCtx) error {
	if o.kind == "gps" {
		return stripGPS(ec.ref)
	}
	return nil
}

type frameOp struct {
	mode  string
	index int
}

func (o frameOp) label() string        { return "frame-" + o.mode }
func (o frameOp) random() bool         { return false }
func (o frameOp) apply(*execCtx) error { return nil }

type delayOp struct{ ms []int }

func (o delayOp) label() string { return "frame-delay" }
func (o delayOp) random() bool  { return false }
func (o delayOp) apply(ec *execCtx) error {
	if err := ec.ref.SetPageDelay(o.ms); err != nil {
		return wrap("frame-delay", ErrUnsupportedOperation, err)
	}
	return nil
}

type loopOp struct{ n int }

func (o loopOp) label() string { return "loop" }
func (o loopOp) random() bool  { return false }
func (o loopOp) apply(ec *execCtx) error {
	if err := ec.ref.SetLoop(o.n); err != nil {
		return wrap("loop", ErrUnsupportedOperation, err)
	}
	return nil
}

type watermarkOp struct{ w markSpec }

func (o watermarkOp) label() string           { return "watermark" }
func (o watermarkOp) random() bool            { return true }
func (o watermarkOp) apply(ec *execCtx) error { return applyWatermark(ec, o.w) }

func normDeg(d float64) float64 {
	d = math.Mod(d, 360)
	if d < 0 {
		d += 360
	}
	return d
}

func limitScale(s float64, g geo) float64 {
	if g.noEnlarge && s > 1 {
		return 1
	}
	if g.noReduce && s < 1 {
		return 1
	}
	if s <= 0 {
		return 1
	}
	return s
}

func frameSize(ref *vips.ImageRef) (w, h, frames int) {
	w = ref.Width()
	full := ref.Height()
	ph := ref.PageHeight()
	if ph <= 0 || ph >= full {
		return w, full, 1
	}
	frames = full / ph
	if frames < 1 {
		frames = 1
	}
	return w, ph, frames
}

func scaleTo(ref *vips.ImageRef, tw, th int, g geo, fit bool) error {
	sw, sh, _ := frameSize(ref)
	if sw < 1 || sh < 1 {
		return wrap("resize", ErrInvalidDimensions, errString("empty image"))
	}
	var s float64
	switch {
	case fit && tw > 0 && th > 0:
		s = math.Min(float64(tw)/float64(sw), float64(th)/float64(sh))
	case tw > 0 && th == 0:
		s = float64(tw) / float64(sw)
	case th > 0 && tw == 0:
		s = float64(th) / float64(sh)
	default:
		return wrap("resize", ErrInvalidDimensions, errString("need a positive dimension"))
	}
	s = limitScale(s, g)
	if math.Abs(s-1) < 1e-9 {
		return nil
	}
	if err := ref.ResizeWithVScale(s, s, g.resample()); err != nil {
		return wrap("resize", ErrInvalidDimensions, err)
	}
	if fit && tw > 0 && th > 0 {
		fw, fh, _ := frameSize(ref)
		cw, ch := fw, fh
		if cw > tw {
			cw = tw
		}
		if ch > th {
			ch = th
		}
		if cw != fw || ch != fh {
			if err := ref.ExtractArea(0, 0, cw, ch); err != nil {
				return wrap("resize", ErrInvalidDimensions, err)
			}
		}
	}
	return nil
}

func fillTo(ref *vips.ImageRef, tw, th int, g geo) error {
	sw, sh, _ := frameSize(ref)
	if sw < 1 || sh < 1 {
		return wrap("fill", ErrInvalidDimensions, errString("empty image"))
	}
	hs := limitScale(float64(tw)/float64(sw), g)
	vs := limitScale(float64(th)/float64(sh), g)
	if math.Abs(hs-1) < 1e-9 && math.Abs(vs-1) < 1e-9 {
		return nil
	}
	if err := ref.ResizeWithVScale(hs, vs, g.resample()); err != nil {
		return wrap("fill", ErrInvalidDimensions, err)
	}
	return nil
}

func coverTo(ref *vips.ImageRef, tw, th int, g geo) error {
	sw, sh, _ := frameSize(ref)
	if sw < 1 || sh < 1 {
		return wrap("cover", ErrInvalidDimensions, errString("empty image"))
	}
	s := limitScale(math.Max(float64(tw)/float64(sw), float64(th)/float64(sh)), g)
	if math.Abs(s-1) >= 1e-9 {
		if err := ref.ResizeWithVScale(s, s, g.resample()); err != nil {
			return wrap("cover", ErrInvalidDimensions, err)
		}
	}
	fw, fh, _ := frameSize(ref)
	cw, ch := tw, th
	if fw < cw {
		cw = fw
	}
	if fh < ch {
		ch = fh
	}
	if cw == fw && ch == fh {
		return nil
	}
	fx, fy := g.focusPoint()
	left := int(math.Round(fx * float64(fw-cw)))
	top := int(math.Round(fy * float64(fh-ch)))
	if left < 0 {
		left = 0
	}
	if top < 0 {
		top = 0
	}
	if left+cw > fw {
		left = fw - cw
	}
	if top+ch > fh {
		top = fh - ch
	}
	if err := ref.ExtractArea(left, top, cw, ch); err != nil {
		return wrap("cover", ErrInvalidDimensions, err)
	}
	return nil
}

func coverAttention(ref *vips.ImageRef, tw, th int, g geo) error {
	if err := coverTo(ref, tw, th, geo{noEnlarge: g.noEnlarge, noReduce: g.noReduce, hasKernel: g.hasKernel, kernel: g.kernel}); err != nil {
		return err
	}
	fw, fh, _ := frameSize(ref)
	if fw < tw || fh < th {
		return nil
	}
	if fw == tw && fh == th {
		return nil
	}
	if err := ref.SmartCrop(tw, th, vips.InterestingAttention); err != nil {
		return wrap("smart-crop", ErrInvalidDimensions, err)
	}
	return nil
}

func padCanvas(ref *vips.ImageRef, tw, th int, g geo) error {
	fw, fh, _ := frameSize(ref)
	if fw > tw || fh > th {
		return wrap("extend", ErrInvalidDimensions, errString("image is larger than the canvas"))
	}
	if fw == tw && fh == th {
		return nil
	}
	fx, fy := g.focusPoint()
	left := int(math.Round(fx * float64(tw-fw)))
	top := int(math.Round(fy * float64(th-fh)))
	bg := g.background().vipsRGBA()
	if err := ref.EmbedBackgroundRGBA(left, top, tw, th, bg); err != nil {
		return wrap("extend", ErrInvalidDimensions, err)
	}
	return nil
}

func applyContrast(ref *vips.ImageRef, c float64) error {
	pivot := 128.0
	switch ref.BandFormat() {
	case vips.BandFormatUshort:
		pivot = 32768
	case vips.BandFormatFloat, vips.BandFormatDouble:
		pivot = 0.5
	}
	bands := ref.Bands()
	alpha := 0
	if ref.HasAlpha() {
		alpha = 1
	}
	a := make([]float64, bands)
	b := make([]float64, bands)
	for i := 0; i < bands-alpha; i++ {
		a[i] = c
		b[i] = pivot * (1 - c)
	}
	if alpha == 1 {
		a[bands-1] = 1
	}
	return ref.Linear(a, b)
}

func applyExposure(ref *vips.ImageRef, stops float64) error {
	factor := math.Pow(2, stops)
	bands := ref.Bands()
	alpha := 0
	if ref.HasAlpha() {
		alpha = 1
	}
	a := make([]float64, bands)
	b := make([]float64, bands)
	for i := 0; i < bands-alpha; i++ {
		a[i] = factor
	}
	if alpha == 1 {
		a[bands-1] = 1
	}
	return ref.Linear(a, b)
}

func stripGPS(ref *vips.ImageRef) error {
	var keep []string
	for _, field := range ref.ImageFields() {
		if !containsGPS(field) {
			keep = append(keep, field)
		}
	}
	if err := ref.RemoveMetadata(keep...); err != nil {
		return wrap("strip-gps", ErrInvalidInput, err)
	}
	return nil
}

func containsGPS(field string) bool {
	for i := 0; i+2 < len(field); i++ {
		if (field[i] == 'G' || field[i] == 'g') && (field[i+1] == 'P' || field[i+1] == 'p') && (field[i+2] == 'S' || field[i+2] == 's') {
			return true
		}
	}
	return false
}

func homography(dst, src [4]Point) ([8]float64, error) {
	var m [8][8]float64
	var b [8]float64
	for i := 0; i < 4; i++ {
		x, y := dst[i].X, dst[i].Y
		u, v := src[i].X, src[i].Y
		r := i * 2
		m[r] = [8]float64{x, y, 1, 0, 0, 0, -u * x, -u * y}
		b[r] = u
		m[r+1] = [8]float64{0, 0, 0, x, y, 1, -v * x, -v * y}
		b[r+1] = v
	}
	return solve8(m, b)
}

func solve8(m [8][8]float64, b [8]float64) ([8]float64, error) {
	var out [8]float64
	for col := 0; col < 8; col++ {
		pivot := col
		best := math.Abs(m[col][col])
		for r := col + 1; r < 8; r++ {
			if v := math.Abs(m[r][col]); v > best {
				best = v
				pivot = r
			}
		}
		if best < 1e-12 {
			return out, errString("perspective points are degenerate")
		}
		m[col], m[pivot] = m[pivot], m[col]
		b[col], b[pivot] = b[pivot], b[col]
		div := m[col][col]
		for c := col; c < 8; c++ {
			m[col][c] /= div
		}
		b[col] /= div
		for r := 0; r < 8; r++ {
			if r == col {
				continue
			}
			f := m[r][col]
			for c := col; c < 8; c++ {
				m[r][c] -= f * m[col][c]
			}
			b[r] -= f * b[col]
		}
	}
	for i := 0; i < 8; i++ {
		out[i] = b[i]
	}
	return out, nil
}

func applyHomography(h [8]float64, x, y float64) (float64, float64) {
	den := h[6]*x + h[7]*y + 1
	if den == 0 {
		return 0, 0
	}
	return (h[0]*x + h[1]*y + h[2]) / den, (h[3]*x + h[4]*y + h[5]) / den
}
