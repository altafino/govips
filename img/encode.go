package img

import (
	"io"

	"github.com/altafino/govips/v2/vips"
)

func encodeImage(ref *vips.ImageRef, st state, stats *Stats) ([]byte, error) {
	format, err := resolveFormat(ref, st)
	if err != nil {
		return nil, err
	}
	limits := st.effectiveLimits()
	if !allowedFormat(limits.AllowedOutputs, format) {
		return nil, wrap("encode", ErrUnsupportedFormat, errString(format.String()+" is not an allowed output"))
	}
	if !CanWrite(format) {
		if readOnly(format) {
			return nil, wrap("encode", ErrUnsupportedOperation, errString(format.String()+" cannot be written"))
		}
		return nil, wrap("encode", ErrCodecUnavailable, errString(format.String()+" is not available in this libvips build"))
	}
	buf, quality, attempts, err := encodeSearch(ref, st, format)
	if err != nil {
		return nil, err
	}
	if int64(len(buf)) > limits.MaxOutputBytes {
		return nil, wrap("encode", ErrOutputTooLarge, errString("encoded image exceeds MaxOutputBytes"))
	}
	stats.OutputBytes = len(buf)
	stats.OutputFormat = format
	stats.Quality = quality
	stats.Attempts = attempts
	stats.OutputWidth, stats.OutputHeight, _ = frameSize(ref)
	finishRatio(stats)
	return buf, nil
}

func encodeToWriter(ref *vips.ImageRef, st state, w io.Writer) error {
	format, err := resolveFormat(ref, st)
	if err != nil {
		return err
	}
	if !CanWrite(format) {
		return wrap("encode", ErrCodecUnavailable, errString(format.String()+" is not available"))
	}
	switch format {
	case FormatJPEG:
		return ref.SaveToWriterJpeg(w, jpegParams(st, format, qualityOr(st, 80)))
	case FormatPNG:
		return ref.SaveToWriterPng(w, pngParams(st))
	case FormatWebP:
		return ref.SaveToWriterWebp(w, webpParams(st, qualityOr(st, 80), 0))
	case FormatGIF:
		return ref.SaveToWriterGif(w, gifParams(st))
	case FormatTIFF:
		return ref.SaveToWriterTiff(w, tiffParams(st, qualityOr(st, 80)))
	case FormatHEIF, FormatHEIC:
		return ref.SaveToWriterHeif(w, heifParams(st, qualityOr(st, 80)))
	default:
		buf, _, _, err := encodeSearch(ref, st, format)
		if err != nil {
			return err
		}
		_, err = w.Write(buf)
		if err != nil {
			return wrap("encode", ErrEncodeFailed, err)
		}
		return nil
	}
}

func resolveFormat(ref *vips.ImageRef, st state) (Format, error) {
	if st.autoFormat && !st.formatSet {
		return chooseFormat(ref), nil
	}
	if st.formatSet && st.format != FormatOriginal {
		return st.format, nil
	}
	f := formatFromVips(ref.OriginalFormat())
	if f == FormatOriginal {
		f = formatFromVips(ref.Format())
	}
	if f == FormatOriginal {
		f = FormatPNG
	}
	return f, nil
}

func chooseFormat(ref *vips.ImageRef) Format {
	_, _, frames := frameSize(ref)
	if frames > 1 {
		if CanWrite(FormatWebP) {
			return FormatWebP
		}
		if CanWrite(FormatGIF) {
			return FormatGIF
		}
		return FormatPNG
	}
	if ref.HasAlpha() {
		if CanWrite(FormatWebP) {
			return FormatWebP
		}
		return FormatPNG
	}
	entropy, err := ref.HistogramEntropy()
	if err == nil && entropy < 4 && CanWrite(FormatPNG) {
		return FormatPNG
	}
	if CanWrite(FormatWebP) {
		return FormatWebP
	}
	return FormatJPEG
}

func encodeSearch(ref *vips.ImageRef, st state, format Format) ([]byte, int, int, error) {
	quality := qualityOr(st, defaultQuality(format))
	lo, hi := st.qmin, st.qmax
	if lo == 0 {
		lo = quality
	}
	if hi == 0 {
		hi = quality
	}
	if st.maxSize > 0 && lo == hi && st.qmin == 0 {
		lo, hi = 40, quality
		if hi < lo {
			lo, hi = hi, lo
		}
	}
	if st.maxSize > 0 && format == FormatWebP && webpTargetOK() && st.qmin == 0 && !st.allowResize {
		buf, err := exportAt(ref, st, format, quality, st.maxSize)
		if err != nil {
			return nil, 0, 1, err
		}
		if len(buf) > st.maxSize {
			return nil, quality, 1, wrap("encode", ErrTargetSizeUnreachable, errString("webp target size was not met"))
		}
		return buf, quality, 1, nil
	}
	if st.maxSize == 0 && st.qmin == 0 {
		buf, err := exportAt(ref, st, format, quality, 0)
		return buf, quality, 1, err
	}
	var best []byte
	bestQ := 0
	attempts := 0
	for attempts < 8 && lo <= hi {
		q := (lo + hi) / 2
		attempts++
		buf, err := exportAt(ref, st, format, q, 0)
		if err != nil {
			return nil, q, attempts, err
		}
		if st.maxSize == 0 || len(buf) <= st.maxSize {
			best = buf
			bestQ = q
			lo = q + 1
		} else {
			hi = q - 1
		}
	}
	if st.maxSize > 0 && (best == nil || len(best) > st.maxSize) {
		if st.allowResize {
			return resizeForSize(ref, st, format, lo, attempts)
		}
		return nil, bestQ, attempts, wrap("encode", ErrTargetSizeUnreachable, errString("quality search could not reach the size"))
	}
	if best == nil {
		return nil, 0, attempts, wrap("encode", ErrEncodeFailed, errString("no encode succeeded"))
	}
	return best, bestQ, attempts, nil
}

func resizeForSize(ref *vips.ImageRef, st state, format Format, minQ, attempts int) ([]byte, int, int, error) {
	work, err := ref.Copy()
	if err != nil {
		return nil, minQ, attempts, wrap("encode", ErrEncodeFailed, err)
	}
	defer work.Close()
	q := minQ
	if q < 1 {
		q = 40
	}
	for step := 0; step < 4 && attempts < 12; step++ {
		if err := work.Resize(0.85, vips.KernelLanczos3); err != nil {
			return nil, q, attempts, wrap("encode", ErrInvalidDimensions, err)
		}
		attempts++
		buf, err := exportAt(work, st, format, q, 0)
		if err != nil {
			return nil, q, attempts, err
		}
		if len(buf) <= st.maxSize {
			return buf, q, attempts, nil
		}
	}
	return nil, q, attempts, wrap("encode", ErrTargetSizeUnreachable, errString("size was not reached after scaling"))
}

func exportAt(ref *vips.ImageRef, st state, format Format, quality, target int) ([]byte, error) {
	var buf []byte
	var err error
	switch format {
	case FormatJPEG:
		buf, _, err = ref.ExportJpeg(jpegParams(st, format, quality))
	case FormatPNG:
		buf, _, err = ref.ExportPng(pngParams(st))
	case FormatWebP:
		buf, _, err = ref.ExportWebp(webpParams(st, quality, target))
	case FormatAVIF:
		buf, _, err = ref.ExportAvif(avifParams(st, quality))
	case FormatGIF:
		buf, _, err = ref.ExportGIF(gifParams(st))
	case FormatTIFF:
		buf, _, err = ref.ExportTiff(tiffParams(st, quality))
	case FormatHEIF, FormatHEIC:
		buf, _, err = ref.ExportHeif(heifParams(st, quality))
	case FormatJXL:
		buf, _, err = ref.ExportJxl(jxlParams(st, quality))
	case FormatJP2K:
		p := vips.NewJp2kExportParams()
		p.Quality = quality
		if keep, ok := foreignKeep(st); ok {
			p.Keep = keep
		}
		buf, _, err = ref.ExportJp2k(p)
	case FormatBMP:
		p := vips.NewMagickExportParams()
		p.Format = "bmp"
		p.Quality = quality
		buf, _, err = ref.ExportMagick(p)
	case FormatICO:
		p := vips.NewMagickExportParams()
		p.Format = "ico"
		p.Quality = quality
		buf, _, err = ref.ExportMagick(p)
	default:
		return nil, wrap("encode", ErrUnsupportedOperation, errString(format.String()))
	}
	if err != nil {
		return nil, wrap("encode", ErrEncodeFailed, err)
	}
	return buf, nil
}

func qualityOr(st state, fallback int) int {
	if st.quality > 0 {
		return st.quality
	}
	return fallback
}

func defaultQuality(f Format) int {
	switch f {
	case FormatWebP, FormatJXL:
		return 75
	case FormatPNG, FormatGIF, FormatBMP, FormatICO:
		return 80
	default:
		return 80
	}
}

func jpegParams(st state, _ Format, quality int) *vips.JpegExportParams {
	p := vips.NewJpegExportParams()
	p.Quality = quality
	p.Interlace = false
	if st.optimize {
		p.OptimizeCoding = true
	}
	if o, ok := st.formatOpts.(JPEGOptions); ok {
		p.Interlace = o.Progressive
		p.OptimizeCoding = p.OptimizeCoding || o.OptimizeCoding
		p.TrellisQuant = o.TrellisQuant
		p.OvershootDeringing = o.OvershootDeringing
		p.OptimizeScans = o.OptimizeScans
		if o.Subsample {
			p.SubsampleMode = vips.VipsForeignSubsampleOn
		}
	}
	assignKeep(&p.StripMetadata, &p.Keep, st)
	return p
}

func pngParams(st state) *vips.PngExportParams {
	p := vips.NewPngExportParams()
	if o, ok := st.formatOpts.(PNGOptions); ok {
		if o.Compression > 0 {
			p.Compression = o.Compression
		}
		p.Palette = o.Palette
		p.Quality = o.Quality
		p.Interlace = o.Interlace
	}
	assignKeep(&p.StripMetadata, &p.Keep, st)
	return p
}

func webpParams(st state, quality, target int) *vips.WebpExportParams {
	p := vips.NewWebpExportParams()
	p.Quality = quality
	p.Lossless = st.lossless
	if st.effort > 0 {
		p.ReductionEffort = st.effort
	} else if st.optimize {
		p.ReductionEffort = 4
	}
	p.NearLossless = st.nearLossless
	if target > 0 {
		p.TargetSize = target
	}
	assignKeep(&p.StripMetadata, &p.Keep, st)
	return p
}

func avifParams(st state, quality int) *vips.AvifExportParams {
	p := vips.NewAvifExportParams()
	p.Quality = quality
	p.Lossless = st.lossless
	if st.effort > 0 {
		p.Effort = st.effort
	} else if st.optimize {
		p.Effort = 4
	}
	if st.bitdepth > 0 {
		p.Bitdepth = st.bitdepth
	}
	assignKeep(&p.StripMetadata, &p.Keep, st)
	return p
}

func gifParams(st state) *vips.GifExportParams {
	p := vips.NewGifExportParams()
	if st.effort > 0 {
		p.Effort = st.effort
	}
	if st.bitdepth > 0 {
		p.Bitdepth = st.bitdepth
	}
	if o, ok := st.formatOpts.(GIFOptions); ok && o.Dither > 0 {
		p.Dither = o.Dither
	}
	assignKeep(&p.StripMetadata, &p.Keep, st)
	return p
}

func tiffParams(st state, quality int) *vips.TiffExportParams {
	p := vips.NewTiffExportParams()
	p.Quality = quality
	if o, ok := st.formatOpts.(TIFFOptions); ok {
		switch o.Compression {
		case TIFFDeflate:
			p.Compression = vips.TiffCompressionDeflate
		case TIFFJPEG:
			p.Compression = vips.TiffCompressionJpeg
		case TIFFNone:
			p.Compression = vips.TiffCompressionNone
		default:
			p.Compression = vips.TiffCompressionLzw
		}
	}
	assignKeep(&p.StripMetadata, &p.Keep, st)
	return p
}

func heifParams(st state, quality int) *vips.HeifExportParams {
	p := vips.NewHeifExportParams()
	p.Quality = quality
	p.Lossless = st.lossless
	if st.effort > 0 {
		p.Effort = st.effort
	}
	if st.bitdepth > 0 {
		p.Bitdepth = st.bitdepth
	}
	if keep, ok := foreignKeep(st); ok {
		p.Keep = keep
	}
	return p
}

func jxlParams(st state, quality int) *vips.JxlExportParams {
	p := vips.NewJxlExportParams()
	p.Quality = quality
	p.Lossless = st.lossless
	if st.effort > 0 {
		p.Effort = st.effort
	}
	if st.distance > 0 {
		p.Distance = st.distance
	}
	if keep, ok := foreignKeep(st); ok {
		p.Keep = keep
	}
	return p
}

func assignKeep(strip *bool, keep *vips.ForeignKeep, st state) {
	s, k, set := metaPolicy(st.ops)
	*strip = s
	if set && keepSupported() {
		*keep = k
	}
}

func foreignKeep(st state) (vips.ForeignKeep, bool) {
	_, k, set := metaPolicy(st.ops)
	if !set || !keepSupported() {
		return 0, false
	}
	return k, true
}

func metaPolicy(ops []operation) (strip bool, keep vips.ForeignKeep, set bool) {
	mode := "default"
	icc, exif := false, false
	for _, op := range ops {
		m, ok := op.(metaOp)
		if !ok || m.kind == "gps" {
			continue
		}
		switch m.kind {
		case "strip":
			mode = "none"
			icc, exif = false, false
		case "all":
			mode = "default"
			icc, exif = false, false
		case "icc":
			if mode != "default" {
				mode = "custom"
				icc = true
			}
		case "exif":
			if mode != "default" {
				mode = "custom"
				exif = true
			}
		}
	}
	switch mode {
	case "none":
		return true, vips.ForeignKeepNone, true
	case "custom":
		var k vips.ForeignKeep
		if icc {
			k |= vips.ForeignKeepIcc
		}
		if exif {
			k |= vips.ForeignKeepExif
		}
		if k == 0 {
			k = vips.ForeignKeepNone
		}
		return false, k, true
	default:
		return false, 0, false
	}
}

func keepSupported() bool {
	return vips.MajorVersion > 8 || (vips.MajorVersion == 8 && vips.MinorVersion >= 15)
}

func webpTargetOK() bool {
	if vips.MajorVersion > 8 {
		return true
	}
	if vips.MajorVersion < 8 {
		return false
	}
	if vips.MinorVersion > 17 {
		return true
	}
	return vips.MinorVersion == 17 && vips.MicroVersion >= 4
}

func readOnly(f Format) bool {
	return f == FormatPDF || f == FormatSVG
}
