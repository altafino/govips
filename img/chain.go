package img

import "math"

func checkBox(w, h int, needBoth bool) error {
	if w < 0 || h < 0 {
		return wrap("resize", ErrInvalidDimensions, errString("dimensions must be >= 0"))
	}
	if needBoth && (w < 1 || h < 1) {
		return wrap("resize", ErrInvalidDimensions, errString("both dimensions must be positive"))
	}
	if !needBoth && w == 0 && h == 0 {
		return wrap("resize", ErrInvalidDimensions, errString("at least one dimension must be positive"))
	}
	return nil
}

func takeGeo(st *state) geo {
	g := st.defGeo
	st.defGeo = geo{}
	return g
}

// Resize scales the image. A zero side keeps the aspect ratio.
// When both sides are set the image fits inside the box, same as Fit.
func (s stream[T]) Resize(width, height int) T {
	return s.call(func(st *state) {
		if err := checkBox(width, height, false); err != nil {
			st.fail(err)
			return
		}
		kind := geoResize
		if height == 0 {
			kind = geoResizeW
		} else if width == 0 {
			kind = geoResizeH
		}
		st.ops = append(st.ops, boxOp{kind: kind, w: width, h: height, g: takeGeo(st)})
	})
}

// ResizeWidth sets the width and keeps the aspect ratio.
func (s stream[T]) ResizeWidth(width int) T { return s.Resize(width, 0) }

// ResizeHeight sets the height and keeps the aspect ratio.
func (s stream[T]) ResizeHeight(height int) T { return s.Resize(0, height) }

// Fit scales inside the box and keeps the aspect ratio.
// The result may be shorter than the box on one axis.
func (s stream[T]) Fit(width, height int) T {
	return s.box(geoFit, width, height)
}

// Contain scales inside the box and pads to the exact size.
func (s stream[T]) Contain(width, height int) T {
	return s.box(geoContain, width, height)
}

// Cover fills the box and crops the overflow. Focus and Gravity choose the window.
func (s stream[T]) Cover(width, height int) T {
	return s.box(geoCover, width, height)
}

// Fill stretches to the exact box.
func (s stream[T]) Fill(width, height int) T {
	return s.box(geoFill, width, height)
}

// Stretch is Fill.
func (s stream[T]) Stretch(width, height int) T { return s.Fill(width, height) }

// Thumbnail fits inside the box and does not enlarge.
// A leading Thumbnail on a still JPEG, PNG, or BMP uses shrink-on-load.
func (s stream[T]) Thumbnail(width, height int) T {
	return s.box(geoThumb, width, height)
}

func (s stream[T]) box(kind geoKind, w, h int) T {
	return s.call(func(st *state) {
		if err := checkBox(w, h, true); err != nil {
			st.fail(err)
			return
		}
		st.ops = append(st.ops, boxOp{kind: kind, w: w, h: h, g: takeGeo(st)})
	})
}

// Crop extracts a rectangle. The rectangle must lie inside the frame.
func (s stream[T]) Crop(left, top, width, height int) T {
	return s.call(func(st *state) {
		if left < 0 || top < 0 || width < 1 || height < 1 {
			st.fail(wrap("Crop", ErrInvalidDimensions, errString("crop is outside the image")))
			return
		}
		st.ops = append(st.ops, cropOp{left: left, top: top, w: width, h: height})
	})
}

// Extract is Crop.
func (s stream[T]) Extract(left, top, width, height int) T {
	return s.Crop(left, top, width, height)
}

// SmartCrop attention-crops. With no previous size it crops a square of the
// shorter side. After Thumbnail, Fit, or Cover it attention-crops to that box.
func (s stream[T]) SmartCrop() T {
	return s.call(func(st *state) {
		st.ops = append(st.ops, smartOp{})
	})
}

// Pad adds pixels on every side using the background color.
func (s stream[T]) Pad(pixels int) T {
	return s.call(func(st *state) {
		if pixels < 0 {
			st.fail(wrap("Pad", ErrInvalidDimensions, errString("padding must be >= 0")))
			return
		}
		if pixels == 0 {
			return
		}
		st.ops = append(st.ops, padOp{px: pixels, g: takeGeo(st)})
	})
}

// Extend places the image on a larger canvas. The background and gravity
// come from the geometry modifiers.
func (s stream[T]) Extend(width, height int) T {
	return s.call(func(st *state) {
		if width < 1 || height < 1 {
			st.fail(wrap("Extend", ErrInvalidDimensions, errString("canvas must be positive")))
			return
		}
		st.ops = append(st.ops, extendOp{w: width, h: height, g: takeGeo(st)})
	})
}

// Trim removes a flat border. threshold is the maximum channel distance, 0..255.
func (s stream[T]) Trim(threshold float64) T {
	return s.call(func(st *state) {
		if threshold < 0 || threshold > 255 || math.IsNaN(threshold) {
			st.fail(wrap("Trim", ErrInvalidInput, errString("threshold must be from 0 to 255")))
			return
		}
		st.ops = append(st.ops, trimOp{threshold: threshold, g: takeGeo(st)})
	})
}

// Scale multiplies both axes. 1 is a no-op. 0.5 is 50 percent.
func (s stream[T]) Scale(factor float64) T {
	return s.call(func(st *state) {
		if factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
			st.fail(wrap("Scale", ErrInvalidDimensions, errString("scale must be positive")))
			return
		}
		st.ops = append(st.ops, scaleOp{factor: factor, g: takeGeo(st)})
	})
}

// Zoom repeats pixels by integer factors. Both factors must be >= 1.
func (s stream[T]) Zoom(x, y int) T {
	return s.call(func(st *state) {
		if x < 1 || y < 1 {
			st.fail(wrap("Zoom", ErrInvalidDimensions, errString("zoom factors must be >= 1")))
			return
		}
		st.ops = append(st.ops, zoomOp{x: x, y: y})
	})
}

// Rotate turns the image clockwise by degrees.
// Multiples of 90 use a lossless rotate. Other angles resample.
func (s stream[T]) Rotate(degrees float64) T {
	return s.call(func(st *state) {
		if math.IsNaN(degrees) || math.IsInf(degrees, 0) {
			st.fail(wrap("Rotate", ErrInvalidInput, errString("angle must be finite")))
			return
		}
		st.ops = append(st.ops, rotateOp{deg: degrees, g: takeGeo(st)})
	})
}

// AutoOrient applies the EXIF orientation and removes the orientation tag.
func (s stream[T]) AutoOrient() T {
	return s.call(func(st *state) { st.ops = append(st.ops, orientOp{}) })
}

// Flip mirrors vertically.
func (s stream[T]) Flip() T {
	return s.call(func(st *state) { st.ops = append(st.ops, flipOp{dir: "flip"}) })
}

// Flop mirrors horizontally.
func (s stream[T]) Flop() T {
	return s.call(func(st *state) { st.ops = append(st.ops, flipOp{dir: "flop"}) })
}

// Mirror is Flop.
func (s stream[T]) Mirror() T { return s.Flop() }

// Transpose swaps the axes, equivalent to a 90 degree clockwise rotate then a horizontal mirror.
func (s stream[T]) Transpose() T {
	return s.call(func(st *state) { st.ops = append(st.ops, flipOp{dir: "transpose"}) })
}

// WithoutEnlargement stops a later or previous geometry step from scaling up.
func (s stream[T]) WithoutEnlargement() T {
	return s.call(func(st *state) {
		if !rewriteLastGeo(st, func(g geo) geo { g.noEnlarge = true; return g }) {
			st.defGeo.noEnlarge = true
		}
	})
}

// WithoutReduction stops a geometry step from scaling down.
func (s stream[T]) WithoutReduction() T {
	return s.call(func(st *state) {
		if !rewriteLastGeo(st, func(g geo) geo { g.noReduce = true; return g }) {
			st.defGeo.noReduce = true
		}
	})
}

// Gravity sets the anchor for the previous geometry operation, or the next one.
func (s stream[T]) Gravity(g Gravity) T {
	return s.call(func(st *state) {
		if !rewriteLastGeo(st, func(cur geo) geo {
			cur.gravity = g
			cur.hasGravity = true
			return cur
		}) {
			st.defGeo.gravity = g
			st.defGeo.hasGravity = true
		}
	})
}

// Focus sets a fractional crop anchor in the range 0..1.
func (s stream[T]) Focus(x, y float64) T {
	return s.call(func(st *state) {
		if x < 0 || x > 1 || y < 0 || y > 1 || math.IsNaN(x) || math.IsNaN(y) {
			st.fail(wrap("Focus", ErrInvalidInput, errString("focus must be from 0 to 1")))
			return
		}
		if !rewriteLastGeo(st, func(cur geo) geo {
			cur.focusX, cur.focusY = x, y
			cur.hasFocus = true
			return cur
		}) {
			st.defGeo.focusX, st.defGeo.focusY = x, y
			st.defGeo.hasFocus = true
		}
	})
}

// Kernel sets the resampler for the previous geometry operation, or the next one.
func (s stream[T]) Kernel(k Kernel) T {
	return s.call(func(st *state) {
		if !rewriteLastGeo(st, func(cur geo) geo {
			cur.kernel = k
			cur.hasKernel = true
			return cur
		}) {
			st.defGeo.kernel = k
			st.defGeo.hasKernel = true
		}
	})
}

// Background sets the padding color for the previous geometry operation, or the next one.
func (s stream[T]) Background(c Color) T {
	return s.call(func(st *state) {
		if !rewriteLastGeo(st, func(cur geo) geo {
			cur.bg = c
			cur.hasBG = true
			return cur
		}) {
			st.defGeo.bg = c
			st.defGeo.hasBG = true
		}
	})
}

func finite(name string, v, min, max float64, includeMin bool) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v > max || (includeMin && v < min) || (!includeMin && v <= min) {
		return wrap(name, ErrInvalidInput, errString("value is outside the documented range"))
	}
	return nil
}

// Brightness multiplies lightness. 1 leaves the image unchanged. The useful range is (0, 5].
func (s stream[T]) Brightness(v float64) T {
	return s.scalar("brightness", v, 0, 5, false)
}

// Contrast scales samples around mid-grey. 1 leaves the image unchanged. The range is (0, 5].
func (s stream[T]) Contrast(v float64) T {
	return s.scalar("contrast", v, 0, 5, false)
}

// Saturation multiplies chroma. 1 leaves the image unchanged. 0 is grey. The range is [0, 5].
func (s stream[T]) Saturation(v float64) T {
	return s.scalar("saturation", v, 0, 5, true)
}

// Hue adds degrees of hue in the range [-360, 360]. 0 leaves the image unchanged.
func (s stream[T]) Hue(degrees float64) T {
	return s.scalar("hue", degrees, -360, 360, true)
}

// Gamma sets the gamma exponent. 1 leaves the image unchanged. The range is (0, 5].
func (s stream[T]) Gamma(v float64) T {
	return s.scalar("gamma", v, 0, 5, false)
}

// Exposure adds photographic stops in the range [-5, 5]. 0 leaves the image unchanged.
func (s stream[T]) Exposure(stops float64) T {
	return s.scalar("exposure", stops, -5, 5, true)
}

func (s stream[T]) scalar(kind string, v, min, max float64, includeMin bool) T {
	return s.call(func(st *state) {
		if err := finite(kind, v, min, max, includeMin); err != nil {
			st.fail(err)
			return
		}
		st.ops = append(st.ops, scalarOp{kind: kind, v: v})
	})
}

// Normalize stretches each band to the full sample range.
func (s stream[T]) Normalize() T {
	return s.call(func(st *state) { st.ops = append(st.ops, namedOp{name: "normalize"}) })
}

// Grayscale converts the image to black and white.
func (s stream[T]) Grayscale() T {
	return s.call(func(st *state) { st.ops = append(st.ops, colorspaceOp{space: "bw"}) })
}

// Invert inverts every color sample.
func (s stream[T]) Invert() T {
	return s.call(func(st *state) { st.ops = append(st.ops, namedOp{name: "invert"}) })
}

// Threshold maps each sample to 0 or 255. Samples greater than or equal to value become 255.
func (s stream[T]) Threshold(value float64) T {
	return s.call(func(st *state) {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			st.fail(wrap("Threshold", ErrInvalidInput, errString("threshold must be finite")))
			return
		}
		st.ops = append(st.ops, scalarOp{kind: "threshold", v: value})
	})
}

// Tint blends toward color. amount is (0, 1]. 0 would be a no-op and is rejected.
func (s stream[T]) Tint(c Color, amount float64) T {
	return s.call(func(st *state) {
		if amount <= 0 || amount > 1 || math.IsNaN(amount) {
			st.fail(wrap("Tint", ErrInvalidInput, errString("amount must be in (0, 1]")))
			return
		}
		st.ops = append(st.ops, tintOp{color: c, amount: amount})
	})
}

// Blur is a Gaussian blur. sigma is the standard deviation in the range (0, 100].
func (s stream[T]) Blur(sigma float64) T { return s.GaussianBlur(sigma) }

// GaussianBlur blurs with the given sigma in the range (0, 100].
func (s stream[T]) GaussianBlur(sigma float64) T {
	return s.call(func(st *state) {
		if sigma <= 0 || sigma > 100 || math.IsNaN(sigma) {
			st.fail(wrap("Blur", ErrInvalidInput, errString("sigma must be in (0, 100]")))
			return
		}
		st.ops = append(st.ops, blurOp{sigma: sigma})
	})
}

// Sharpen sharpens with sigma in the range (0, 10].
func (s stream[T]) Sharpen(sigma float64) T {
	return s.call(func(st *state) {
		if sigma <= 0 || sigma > 10 || math.IsNaN(sigma) {
			st.fail(wrap("Sharpen", ErrInvalidInput, errString("sigma must be in (0, 10]")))
			return
		}
		st.ops = append(st.ops, sharpenOp{sigma: sigma})
	})
}

// Median is a median rank filter. size is the odd window and must be >= 3.
func (s stream[T]) Median(size int) T {
	return s.call(func(st *state) {
		if size < 3 || size%2 == 0 || size > 31 {
			st.fail(wrap("Median", ErrInvalidInput, errString("size must be an odd number from 3 to 31")))
			return
		}
		st.ops = append(st.ops, medianOp{size: size})
	})
}

// ReduceNoise applies a spatial median or, for sigma above 2, a mild Gaussian blur.
// It is not a learned denoiser. sigma is in the range (0, 10].
func (s stream[T]) ReduceNoise(sigma float64) T {
	return s.call(func(st *state) {
		if sigma <= 0 || sigma > 10 || math.IsNaN(sigma) {
			st.fail(wrap("ReduceNoise", ErrInvalidInput, errString("sigma must be in (0, 10]")))
			return
		}
		st.ops = append(st.ops, noiseOp{sigma: sigma})
	})
}

// Pixelate enlarges a downscaled copy with nearest-neighbour sampling.
// factor must be greater than 1.
func (s stream[T]) Pixelate(factor float64) T {
	return s.call(func(st *state) {
		if factor <= 1 || math.IsNaN(factor) || factor > 64 {
			st.fail(wrap("Pixelate", ErrInvalidInput, errString("factor must be in (1, 64]")))
			return
		}
		st.ops = append(st.ops, pixelOp{factor: factor})
	})
}

// Edges runs a Sobel edge detector.
func (s stream[T]) Edges() T {
	return s.call(func(st *state) { st.ops = append(st.ops, namedOp{name: "edges"}) })
}

// Convolve applies a square odd kernel. The kernel is not normalized.
func (s stream[T]) Convolve(kernel [][]float64) T {
	return s.call(func(st *state) {
		if len(kernel) == 0 || len(kernel)%2 == 0 {
			st.fail(wrap("Convolve", ErrInvalidInput, errString("kernel must be square and odd")))
			return
		}
		cp := make([][]float64, len(kernel))
		for y, row := range kernel {
			if len(row) != len(kernel) {
				st.fail(wrap("Convolve", ErrInvalidInput, errString("kernel must be square and odd")))
				return
			}
			cp[y] = append([]float64(nil), row...)
		}
		st.ops = append(st.ops, convOp{k: cp})
	})
}

// Affine applies a 2D matrix of 4 or 6 values: a, b, c, d, and optional tx, ty.
func (s stream[T]) Affine(matrix []float64) T {
	return s.call(func(st *state) {
		if len(matrix) != 4 && len(matrix) != 6 {
			st.fail(wrap("Affine", ErrInvalidInput, errString("matrix must have 4 or 6 values")))
			return
		}
		st.ops = append(st.ops, affineOp{m: append([]float64(nil), matrix...), g: takeGeo(st)})
	})
}

// Perspective warps src, ordered top-left, top-right, bottom-right, bottom-left,
// onto a rectangle of width by height. It resamples with Mapim.
func (s stream[T]) Perspective(width, height int, src [4]Point) T {
	return s.call(func(st *state) {
		if width < 1 || height < 1 {
			st.fail(wrap("Perspective", ErrInvalidDimensions, errString("output size must be positive")))
			return
		}
		st.ops = append(st.ops, perspOp{w: width, h: height, src: src})
	})
}

// RemoveBackground makes pixels within tolerance of color transparent.
// tolerance is the Euclidean RGB distance, 0..442. This materializes pixels.
func (s stream[T]) RemoveBackground(c Color, tolerance float64) T {
	return s.call(func(st *state) {
		if tolerance < 0 || tolerance > 442 || math.IsNaN(tolerance) {
			st.fail(wrap("RemoveBackground", ErrInvalidInput, errString("tolerance must be from 0 to 442")))
			return
		}
		st.ops = append(st.ops, knockoutOp{color: c, tol: tolerance})
	})
}

// EnsureAlpha adds an opaque alpha channel when the image has none.
func (s stream[T]) EnsureAlpha() T {
	return s.call(func(st *state) { st.ops = append(st.ops, namedOp{name: "alpha"}) })
}

// ExtractAlpha keeps the alpha band and drops the color.
func (s stream[T]) ExtractAlpha() T {
	return s.call(func(st *state) { st.ops = append(st.ops, namedOp{name: "extract-alpha"}) })
}

// Flatten composites the alpha channel over a background color.
func (s stream[T]) Flatten(c Color) T {
	return s.call(func(st *state) { st.ops = append(st.ops, flattenOp{color: c}) })
}

// RGB converts to 8-bit sRGB. libvips routes colour through sRGB rather than
// a separate RGB interpretation.
func (s stream[T]) RGB() T { return s.space("rgb") }

// SRGB converts to sRGB.
func (s stream[T]) SRGB() T { return s.space("srgb") }

// CMYK converts to CMYK.
func (s stream[T]) CMYK() T { return s.space("cmyk") }

// LAB converts to CIELAB.
func (s stream[T]) LAB() T { return s.space("lab") }

func (s stream[T]) space(name string) T {
	return s.call(func(st *state) { st.ops = append(st.ops, colorspaceOp{space: name}) })
}

// ConvertICC transforms to the ICC profile at path.
func (s stream[T]) ConvertICC(path string) T {
	return s.call(func(st *state) {
		if path == "" {
			st.fail(wrap("ConvertICC", ErrInvalidInput, errString("empty profile path")))
			return
		}
		st.ops = append(st.ops, colorspaceOp{space: "icc", profile: path})
	})
}

// RemoveProfile removes the embedded ICC profile.
func (s stream[T]) RemoveProfile() T {
	return s.call(func(st *state) { st.ops = append(st.ops, colorspaceOp{space: "remove-icc"}) })
}

// KeepProfile is a metadata policy: retain the ICC profile at encode time.
func (s stream[T]) KeepProfile() T { return s.KeepICC() }

// StripMetadata drops metadata at encode time.
func (s stream[T]) StripMetadata() T {
	return s.call(func(st *state) { st.ops = append(st.ops, metaOp{kind: "strip"}) })
}

// StripGPS removes GPS EXIF fields and leaves the rest of the metadata policy.
func (s stream[T]) StripGPS() T {
	return s.call(func(st *state) { st.ops = append(st.ops, metaOp{kind: "gps"}) })
}

// KeepMetadata retains metadata at encode time.
func (s stream[T]) KeepMetadata() T {
	return s.call(func(st *state) { st.ops = append(st.ops, metaOp{kind: "all"}) })
}

// KeepICC retains the ICC profile when metadata is otherwise stripped.
func (s stream[T]) KeepICC() T {
	return s.call(func(st *state) { st.ops = append(st.ops, metaOp{kind: "icc"}) })
}

// KeepEXIF retains EXIF when metadata is otherwise stripped.
func (s stream[T]) KeepEXIF() T {
	return s.call(func(st *state) { st.ops = append(st.ops, metaOp{kind: "exif"}) })
}

// AllFrames loads every frame, subject to MaxFrames.
func (s stream[T]) AllFrames() T {
	return s.call(func(st *state) { st.ops = append(st.ops, frameOp{mode: "all"}) })
}

// FirstFrame loads only the first frame or page.
func (s stream[T]) FirstFrame() T {
	return s.call(func(st *state) { st.ops = append(st.ops, frameOp{mode: "first"}) })
}

// Frame loads one frame. index is zero-based.
func (s stream[T]) Frame(index int) T {
	return s.call(func(st *state) {
		if index < 0 {
			st.fail(wrap("Frame", ErrInvalidInput, errString("frame index must be >= 0")))
			return
		}
		st.ops = append(st.ops, frameOp{mode: "index", index: index})
	})
}

// Page is Frame.
func (s stream[T]) Page(index int) T { return s.Frame(index) }

// FrameDelay sets the per-frame delay in milliseconds.
func (s stream[T]) FrameDelay(ms ...int) T {
	return s.call(func(st *state) {
		if len(ms) == 0 {
			st.fail(wrap("FrameDelay", ErrInvalidInput, errString("delay list is empty")))
			return
		}
		for _, v := range ms {
			if v < 0 {
				st.fail(wrap("FrameDelay", ErrInvalidInput, errString("delay must be >= 0")))
				return
			}
		}
		st.ops = append(st.ops, delayOp{ms: append([]int(nil), ms...)})
	})
}

// LoopCount sets the animation loop count. 0 means loop forever for GIF.
func (s stream[T]) LoopCount(n int) T {
	return s.call(func(st *state) {
		if n < 0 {
			st.fail(wrap("LoopCount", ErrInvalidInput, errString("loop count must be >= 0")))
			return
		}
		st.ops = append(st.ops, loopOp{n: n})
	})
}

// JPEG encodes JPEG at quality 1..100.
func (s stream[T]) JPEG(quality int) T { return s.qualityFormat("JPEG", FormatJPEG, quality) }

// PNG encodes PNG.
func (s stream[T]) PNG() T {
	return s.call(func(st *state) { setFormat(st, FormatPNG, 0) })
}

// WebP encodes WebP at quality 1..100.
func (s stream[T]) WebP(quality int) T { return s.qualityFormat("WebP", FormatWebP, quality) }

// AVIF encodes AVIF at quality 1..100.
func (s stream[T]) AVIF(quality int) T { return s.qualityFormat("AVIF", FormatAVIF, quality) }

// GIF encodes GIF.
func (s stream[T]) GIF() T {
	return s.call(func(st *state) { setFormat(st, FormatGIF, 0) })
}

// TIFF encodes TIFF.
func (s stream[T]) TIFF() T {
	return s.call(func(st *state) { setFormat(st, FormatTIFF, 0) })
}

// HEIF encodes HEIF at quality 1..100.
func (s stream[T]) HEIF(quality int) T { return s.qualityFormat("HEIF", FormatHEIF, quality) }

// HEIC encodes HEIC at quality 1..100.
func (s stream[T]) HEIC(quality int) T { return s.qualityFormat("HEIC", FormatHEIC, quality) }

// JXL encodes JPEG XL at quality 1..100.
func (s stream[T]) JXL(quality int) T { return s.qualityFormat("JXL", FormatJXL, quality) }

func (s stream[T]) qualityFormat(name string, f Format, quality int) T {
	return s.call(func(st *state) {
		if quality < 1 || quality > 100 {
			st.fail(wrap(name, ErrInvalidInput, errString("quality must be from 1 to 100")))
			return
		}
		setFormat(st, f, quality)
	})
}

// BMP encodes BMP when the magick saver is available.
func (s stream[T]) BMP() T {
	return s.call(func(st *state) { setFormat(st, FormatBMP, 0) })
}

// ICO encodes ICO when the magick saver is available.
func (s stream[T]) ICO() T {
	return s.call(func(st *state) { setFormat(st, FormatICO, 0) })
}

// OriginalFormat keeps the container detected from the input.
func (s stream[T]) OriginalFormat() T {
	return s.call(func(st *state) {
		st.original = true
		st.formatSet = false
		st.autoFormat = false
		st.formatOpts = nil
	})
}

// UseFormat forces a container. HTTP negotiation uses this after AutoFormat.
func (s stream[T]) UseFormat(f Format) T {
	return s.call(func(st *state) {
		st.format = f
		st.formatSet = true
		st.original = false
		st.autoFormat = false
		st.formatOpts = nil
	})
}

// JPEGWithOptions encodes JPEG with explicit encoder flags.
func (s stream[T]) JPEGWithOptions(o JPEGOptions) T {
	return s.withOpts(FormatJPEG, o.Quality, o)
}

// PNGWithOptions encodes PNG with explicit encoder flags.
func (s stream[T]) PNGWithOptions(o PNGOptions) T {
	return s.call(func(st *state) {
		if o.Compression < 0 || o.Compression > 9 {
			st.fail(wrap("PNG", ErrInvalidInput, errString("compression must be from 0 to 9")))
			return
		}
		setFormat(st, FormatPNG, 0)
		st.formatOpts = o
	})
}

// WebPWithOptions encodes WebP with explicit encoder flags.
func (s stream[T]) WebPWithOptions(o WebPOptions) T {
	return s.call(func(st *state) {
		if o.Effort < 0 || o.Effort > 6 {
			st.fail(wrap("WebP", ErrInvalidInput, errString("effort must be from 0 to 6")))
			return
		}
		q := o.Quality
		if o.Lossless {
			q = 0
		}
		setFormat(st, FormatWebP, q)
		st.lossless = o.Lossless
		st.nearLossless = o.NearLossless
		st.effort = o.Effort
		st.formatOpts = o
	})
}

// AVIFWithOptions encodes AVIF with explicit encoder flags.
func (s stream[T]) AVIFWithOptions(o AVIFOptions) T {
	return s.call(func(st *state) {
		if o.Effort < 0 || o.Effort > 9 {
			st.fail(wrap("AVIF", ErrInvalidInput, errString("effort must be from 0 to 9")))
			return
		}
		q := o.Quality
		if o.Lossless {
			q = 0
		}
		setFormat(st, FormatAVIF, q)
		st.lossless = o.Lossless
		st.effort = o.Effort
		st.bitdepth = o.Bitdepth
		st.formatOpts = o
	})
}

// GIFWithOptions encodes GIF with explicit encoder flags.
func (s stream[T]) GIFWithOptions(o GIFOptions) T {
	return s.call(func(st *state) {
		setFormat(st, FormatGIF, 0)
		st.effort = o.Effort
		st.bitdepth = o.Bitdepth
		st.formatOpts = o
	})
}

// TIFFWithOptions encodes TIFF with explicit encoder flags.
func (s stream[T]) TIFFWithOptions(o TIFFOptions) T {
	return s.withOpts(FormatTIFF, o.Quality, o)
}

// HEIFWithOptions encodes HEIF with explicit encoder flags.
func (s stream[T]) HEIFWithOptions(o HEIFOptions) T {
	return s.call(func(st *state) {
		q := o.Quality
		if o.Lossless {
			q = 0
		}
		setFormat(st, FormatHEIF, q)
		st.lossless = o.Lossless
		st.effort = o.Effort
		st.bitdepth = o.Bitdepth
		st.formatOpts = o
	})
}

// JXLWithOptions encodes JPEG XL with explicit encoder flags.
func (s stream[T]) JXLWithOptions(o JXLOptions) T {
	return s.call(func(st *state) {
		q := o.Quality
		if o.Lossless {
			q = 0
		}
		setFormat(st, FormatJXL, q)
		st.lossless = o.Lossless
		st.effort = o.Effort
		st.distance = o.Distance
		st.formatOpts = o
	})
}

func (s stream[T]) withOpts(f Format, quality int, opts any) T {
	return s.call(func(st *state) {
		setFormat(st, f, quality)
		st.formatOpts = opts
	})
}

// Optimize turns on encoder effort flags such as JPEG optimize-coding.
// It does not change dimensions or claim a visual quality.
func (s stream[T]) Optimize() T {
	return s.call(func(st *state) { st.optimize = true })
}

// AutoFormat selects a writable container from animation, alpha, and a
// cheap entropy heuristic. It does not claim the result looks identical.
func (s stream[T]) AutoFormat() T {
	return s.call(func(st *state) {
		st.autoFormat = true
		st.formatSet = false
		st.original = false
	})
}

// MaxFileSize searches quality so the encoded buffer is at most n bytes.
// At most eight encodes are attempted. Dimensions are not changed unless
// AllowResize was set. Failure returns ErrTargetSizeUnreachable.
func (s stream[T]) MaxFileSize(n int) T {
	return s.call(func(st *state) {
		if n < 1 {
			st.fail(wrap("MaxFileSize", ErrInvalidInput, errString("size must be positive")))
			return
		}
		st.maxSize = n
	})
}

// QualityRange bounds the quality search to min..max, inclusive, each 1..100.
func (s stream[T]) QualityRange(min, max int) T {
	return s.call(func(st *state) {
		if min < 1 || max > 100 || min > max {
			st.fail(wrap("QualityRange", ErrInvalidInput, errString("range must satisfy 1 <= min <= max <= 100")))
			return
		}
		st.qmin, st.qmax = min, max
	})
}

// AllowResize permits MaxFileSize to scale the image down, at most four
// times by 15 percent, after the quality search fails. Without this call
// the dimensions stay as the chain specified them.
func (s stream[T]) AllowResize() T {
	return s.call(func(st *state) { st.allowResize = true })
}

// Profile appends a named pipeline. Its encode settings win.
func (s stream[T]) Profile(p Pipeline) T {
	return s.call(func(st *state) {
		extra := p.st.clone()
		st.ops = append(st.ops, extra.ops...)
		if extra.err != nil {
			st.fail(extra.err)
		}
		if extra.formatSet || extra.original || extra.autoFormat {
			st.format = extra.format
			st.formatSet = extra.formatSet
			st.quality = extra.quality
			st.lossless = extra.lossless
			st.effort = extra.effort
			st.original = extra.original
			st.autoFormat = extra.autoFormat
			st.formatOpts = extra.formatOpts
		}
		if extra.optimize {
			st.optimize = true
		}
	})
}

// Watermark composites a mark after the current pixels.
func (s stream[T]) Watermark(mark Watermark) T {
	return s.call(func(st *state) {
		if mark.err != nil {
			st.fail(mark.err)
			return
		}
		st.ops = append(st.ops, watermarkOp{w: mark.spec})
	})
}

// Variants records named branches. Execute loads the source once,
// applies the operations before Variants, then runs each branch on a copy.
func (s stream[T]) Variants(vs ...Branch) T {
	return s.call(func(st *state) {
		if len(vs) == 0 {
			st.fail(wrap("Variants", ErrInvalidPipeline, errString("no variants")))
			return
		}
		seen := map[string]struct{}{}
		out := make([]Branch, 0, len(vs))
		for _, v := range vs {
			if v.name == "" {
				st.fail(wrap("Variants", ErrInvalidPipeline, errString("variant name is empty")))
				return
			}
			if _, ok := seen[v.name]; ok {
				st.fail(wrap("Variants", ErrInvalidPipeline, errString("duplicate variant name")))
				return
			}
			seen[v.name] = struct{}{}
			if v.st.err != nil {
				st.fail(v.st.err)
				return
			}
			out = append(out, v)
		}
		st.variants = out
	})
}

// ParallelVariants runs variant branches on up to n copies.
// n is capped by GOMAXPROCS divided by the libvips thread count.
func (s stream[T]) ParallelVariants(n int) T {
	return s.call(func(st *state) {
		if n < 1 {
			st.fail(wrap("ParallelVariants", ErrInvalidPipeline, errString("workers must be >= 1")))
			return
		}
		st.variantWorkers = n
	})
}

// FailFast stops variant and batch work after the first error.
func (s stream[T]) FailFast() T {
	return s.call(func(st *state) { st.failFast = true })
}
