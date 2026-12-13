package img

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/altafino/govips/v2/vips"
)

func (im Image) render(parent context.Context) (*vips.ImageRef, Stats, error) {
	started := time.Now()
	if im.st.err != nil {
		return nil, Stats{}, im.st.err
	}
	limits := im.st.effectiveLimits()
	ctx, cancel := boundContext(parent, im.st.ctx, limits.Timeout)
	defer cancel()
	comp := compile(im.st.src, im.st, false)
	ref, stats, err := loadSource(ctx, im.st.src, im.st, comp, limits)
	stats.Duration = time.Since(started)
	if err != nil {
		return nil, stats, err
	}
	if err := checkPixels(ref, limits); err != nil {
		ref.Close()
		return nil, stats, err
	}
	stats.InputWidth, stats.InputHeight, _ = frameSize(ref)
	if stats.InputFormat == FormatOriginal || stats.InputFormat == 0 {
		if f := formatFromVips(ref.Format()); f != FormatOriginal {
			stats.InputFormat = f
		}
	}
	ec := &execCtx{ctx: ctx, ref: ref, observer: im.st.observer, limits: limits}
	ec.emit("start", "", nil)
	for _, op := range comp.ops {
		if err := ec.check(); err != nil {
			ref.Close()
			stats.Duration = time.Since(started)
			return nil, stats, err
		}
		if err := op.apply(ec); err != nil {
			ec.emit("op", op.label(), err)
			ref.Close()
			stats.Duration = time.Since(started)
			stats.Operations = append(stats.Operations, op.label())
			return nil, stats, err
		}
		stats.Operations = append(stats.Operations, op.label())
		ec.emit("op", op.label(), nil)
		if err := checkPixels(ref, limits); err != nil {
			ref.Close()
			stats.Duration = time.Since(started)
			return nil, stats, err
		}
	}
	stats.OutputWidth, stats.OutputHeight, _ = frameSize(ref)
	stats.Notes = append(stats.Notes, comp.notes...)
	stats.Duration = time.Since(started)
	var mem vips.MemoryStats
	vips.ReadVipsMemStats(&mem)
	stats.MemHigh = mem.MemHigh
	ec.emit("rendered", "", nil)
	return ref, stats, nil
}

func (im Image) loadOnly(parent context.Context) (*vips.ImageRef, Stats, error) {
	if im.st.err != nil {
		return nil, Stats{}, im.st.err
	}
	limits := im.st.effectiveLimits()
	ctx, cancel := boundContext(parent, im.st.ctx, limits.Timeout)
	defer cancel()
	comp := compile(im.st.src, im.st, false)
	comp.fuse = nil
	ref, stats, err := loadSource(ctx, im.st.src, im.st, comp, limits)
	if err != nil {
		return nil, stats, err
	}
	if err := checkPixels(ref, limits); err != nil {
		ref.Close()
		return nil, stats, err
	}
	return ref, stats, nil
}

func boundContext(parent, stored context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx := parent
	if ctx == nil {
		ctx = stored
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, timeout)
}

func loadSource(ctx context.Context, src source, st state, comp compiled, limits Limits) (*vips.ImageRef, Stats, error) {
	var stats Stats
	if err := ctx.Err(); err != nil {
		return nil, stats, wrap("load", ErrResourceLimit, err)
	}
	switch src.kind {
	case srcStack:
		return loadStack(ctx, src, limits, &stats)
	case srcGrid:
		return loadGrid(ctx, src, limits, &stats)
	case srcCanvas:
		return loadCanvas(src, limits, &stats)
	case srcVips:
		if src.vips == nil {
			return nil, stats, wrap("load", ErrInvalidInput, errString("nil ImageRef"))
		}
		cp, err := src.vips.Copy()
		if err != nil {
			return nil, stats, wrap("load", ErrDecodeFailed, err)
		}
		stats.InputFormat = formatFromVips(cp.Format())
		return cp, stats, nil
	case srcGoImage:
		if src.goImage == nil {
			return nil, stats, wrap("load", ErrInvalidInput, errString("nil image"))
		}
		b := src.goImage.Bounds()
		if int64(b.Dx())*int64(b.Dy()) > limits.MaxPixels || b.Dx() > limits.MaxWidth || b.Dy() > limits.MaxHeight {
			return nil, stats, wrap("load", ErrImageTooLarge, errString("image exceeds the pixel limit"))
		}
		ref, err := vips.NewImageFromGoImage(src.goImage)
		if err != nil {
			return nil, stats, wrap("load", ErrDecodeFailed, err)
		}
		stats.InputFormat = FormatPNG
		return ref, stats, nil
	case srcFile:
		info, err := os.Stat(src.path)
		if err != nil {
			return nil, stats, wrap("load", ErrInvalidInput, err)
		}
		if info.Size() > limits.MaxInputBytes {
			return nil, stats, wrap("load", ErrImageTooLarge, errString("file exceeds MaxInputBytes"))
		}
		stats.InputBytes = int(info.Size())
		kind := sniffSource(src)
		stats.InputFormat = formatFromVips(kind)
		if stats.InputFormat != FormatOriginal && !allowedFormat(limits.AllowedInputs, stats.InputFormat) {
			return nil, stats, wrap("load", ErrUnsupportedFormat, errString(stats.InputFormat.String()+" is not allowed"))
		}
		if comp.fuse != nil {
			ref, err := vips.LoadThumbnailFromFile(src.path, comp.fuse.w, comp.fuse.h, comp.fuse.crop, comp.fuse.size, thumbParams(kind, comp.fuse.auto))
			if err != nil {
				return nil, stats, wrap("load", ErrDecodeFailed, err)
			}
			return ref, stats, nil
		}
		return loadPath(src.path, st, kind, limits, &stats)
	case srcBytes:
		if int64(len(src.data)) > limits.MaxInputBytes {
			return nil, stats, wrap("load", ErrImageTooLarge, errString("buffer exceeds MaxInputBytes"))
		}
		stats.InputBytes = len(src.data)
		kind := sniffSource(src)
		stats.InputFormat = formatFromVips(kind)
		if kind == vips.ImageTypeUnknown && len(src.data) >= 12 {
			return nil, stats, wrap("load", ErrUnsupportedFormat, errString("unrecognized image"))
		}
		if stats.InputFormat != FormatOriginal && !allowedFormat(limits.AllowedInputs, stats.InputFormat) {
			return nil, stats, wrap("load", ErrUnsupportedFormat, errString(stats.InputFormat.String()+" is not allowed"))
		}
		if comp.fuse != nil {
			ref, err := vips.LoadThumbnailFromBuffer(src.data, comp.fuse.w, comp.fuse.h, comp.fuse.crop, comp.fuse.size, thumbParams(kind, comp.fuse.auto))
			if err != nil {
				return nil, stats, wrap("load", ErrDecodeFailed, err)
			}
			return ref, stats, nil
		}
		return loadBuffer(src.data, st, kind, limits, &stats)
	case srcReader:
		if src.reader == nil {
			return nil, stats, wrap("load", ErrInvalidInput, errString("nil reader"))
		}
		if comp.streaming && comp.fuse == nil {
			kind := vips.ImageTypeUnknown
			params := baseParams(st, kind, nil)
			limited := &limitedReader{r: src.reader, n: limits.MaxInputBytes}
			ref, err := vips.LoadImageFromReader(limited, params)
			if err != nil {
				if limited.tripped {
					return nil, stats, wrap("load", ErrImageTooLarge, errString("stream exceeds MaxInputBytes"))
				}
				return nil, stats, wrap("load", ErrDecodeFailed, err)
			}
			stats.InputBytes = int(limited.read)
			stats.InputFormat = formatFromVips(ref.Format())
			return ref, stats, nil
		}
		buf, err := readLimited(src.reader, limits.MaxInputBytes)
		if err != nil {
			return nil, stats, err
		}
		return loadSource(ctx, source{kind: srcBytes, data: buf}, st, comp, limits)
	default:
		return nil, stats, wrap("load", ErrInvalidInput, errString("no source"))
	}
}

func loadPath(path string, st state, kind vips.ImageType, limits Limits, stats *Stats) (*vips.ImageRef, Stats, error) {
	if animatedContainer(kind) && frameMode(st) == "all" {
		return loadAnimatedFile(path, st, kind, limits, stats)
	}
	params := baseParams(st, kind, nil)
	ref, err := vips.LoadImageFromFile(path, params)
	if err != nil {
		return nil, *stats, wrap("load", ErrDecodeFailed, err)
	}
	return ref, *stats, nil
}

func loadBuffer(buf []byte, st state, kind vips.ImageType, limits Limits, stats *Stats) (*vips.ImageRef, Stats, error) {
	if animatedContainer(kind) && frameMode(st) == "all" {
		return loadAnimatedBuffer(buf, st, kind, limits, stats)
	}
	params := baseParams(st, kind, nil)
	ref, err := vips.LoadImageFromBuffer(buf, params)
	if err != nil {
		return nil, *stats, wrap("load", ErrDecodeFailed, err)
	}
	return ref, *stats, nil
}

func loadAnimatedFile(path string, st state, kind vips.ImageType, limits Limits, stats *Stats) (*vips.ImageRef, Stats, error) {
	probe := baseParams(st, kind, nil)
	probe.Page.Set(0)
	probe.NumPages.Set(1)
	ref, err := vips.LoadImageFromFile(path, probe)
	if err != nil {
		return nil, *stats, wrap("load", ErrDecodeFailed, err)
	}
	pages := ref.Pages()
	ref.Close()
	if pages > limits.MaxFrames || pages > limits.MaxPages {
		return nil, *stats, wrap("load", ErrResourceLimit, errString("too many frames"))
	}
	if pages <= 1 {
		params := baseParams(st, kind, nil)
		params.NumPages.Set(1)
		ref, err = vips.LoadImageFromFile(path, params)
		if err != nil {
			return nil, *stats, wrap("load", ErrDecodeFailed, err)
		}
		return ref, *stats, nil
	}
	params := baseParams(st, kind, nil)
	params.NumPages.Set(-1)
	ref, err = vips.LoadImageFromFile(path, params)
	if err != nil {
		return nil, *stats, wrap("load", ErrDecodeFailed, err)
	}
	return ref, *stats, nil
}

func loadAnimatedBuffer(buf []byte, st state, kind vips.ImageType, limits Limits, stats *Stats) (*vips.ImageRef, Stats, error) {
	probe := baseParams(st, kind, nil)
	probe.Page.Set(0)
	probe.NumPages.Set(1)
	ref, err := vips.LoadImageFromBuffer(buf, probe)
	if err != nil {
		return nil, *stats, wrap("load", ErrDecodeFailed, err)
	}
	pages := ref.Pages()
	ref.Close()
	if pages > limits.MaxFrames || pages > limits.MaxPages {
		return nil, *stats, wrap("load", ErrResourceLimit, errString("too many frames"))
	}
	params := baseParams(st, kind, nil)
	if pages <= 1 {
		params.NumPages.Set(1)
	} else {
		params.NumPages.Set(-1)
	}
	ref, err = vips.LoadImageFromBuffer(buf, params)
	if err != nil {
		return nil, *stats, wrap("load", ErrDecodeFailed, err)
	}
	return ref, *stats, nil
}

func frameMode(st state) string {
	mode, _ := frameSelection(st.ops)
	return mode
}

func thumbParams(kind vips.ImageType, auto bool) *vips.ImportParams {
	if kind != vips.ImageTypeJPEG {
		return nil
	}
	p := vips.NewImportParams()
	p.AutoRotate.Set(auto)
	return p
}

func baseParams(st state, kind vips.ImageType, auto *bool) *vips.ImportParams {
	p := vips.NewImportParams()
	p.FailOnError.Set(true)
	mode, index := frameSelection(st.ops)
	switch mode {
	case "first":
		p.Page.Set(0)
		p.NumPages.Set(1)
	case "index":
		p.Page.Set(index)
		p.NumPages.Set(1)
	default:
		if animatedContainer(kind) {
			p.NumPages.Set(-1)
		}
	}
	if auto != nil {
		p.AutoRotate.Set(*auto)
	}
	return p
}

func checkPixels(ref *vips.ImageRef, lim Limits) error {
	w, h, frames := frameSize(ref)
	if w > lim.MaxWidth || h > lim.MaxHeight {
		return wrap("limits", ErrImageTooLarge, errString("dimensions exceed the limit"))
	}
	if int64(w)*int64(h) > lim.MaxPixels {
		return wrap("limits", ErrImageTooLarge, errString("frame pixel count exceeds the limit"))
	}
	if int64(frames)*int64(w)*int64(h) > lim.MaxFramePixels {
		return wrap("limits", ErrImageTooLarge, errString("combined frame pixels exceed the limit"))
	}
	if frames > lim.MaxFrames {
		return wrap("limits", ErrResourceLimit, errString("too many frames"))
	}
	return nil
}

func readLimited(r io.Reader, max int64) ([]byte, error) {
	lr := &io.LimitedReader{R: r, N: max + 1}
	buf, err := io.ReadAll(lr)
	if err != nil {
		return nil, wrap("read", ErrDecodeFailed, err)
	}
	if int64(len(buf)) > max {
		return nil, wrap("read", ErrImageTooLarge, errString("input exceeds MaxInputBytes"))
	}
	return buf, nil
}

type limitedReader struct {
	r       io.Reader
	n       int64
	read    int64
	tripped bool
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.n >= 0 && l.read >= l.n {
		l.tripped = true
		return 0, io.ErrUnexpectedEOF
	}
	if l.n >= 0 && int64(len(p)) > l.n-l.read {
		p = p[:l.n-l.read]
	}
	n, err := l.r.Read(p)
	l.read += int64(n)
	return n, err
}

func loadCanvas(src source, limits Limits, stats *Stats) (*vips.ImageRef, Stats, error) {
	if src.canvasW < 1 || src.canvasH < 1 {
		return nil, *stats, wrap("canvas", ErrInvalidDimensions, errString("canvas must be positive"))
	}
	if src.canvasW > limits.MaxWidth || src.canvasH > limits.MaxHeight || int64(src.canvasW)*int64(src.canvasH) > limits.MaxPixels {
		return nil, *stats, wrap("canvas", ErrImageTooLarge, errString("canvas exceeds the limit"))
	}
	ref, err := vips.Black(src.canvasW, src.canvasH)
	if err != nil {
		return nil, *stats, wrap("canvas", ErrInvalidDimensions, err)
	}
	if err := ref.ToColorSpace(vips.InterpretationSRGB); err != nil {
		ref.Close()
		return nil, *stats, wrap("canvas", ErrInvalidDimensions, err)
	}
	if err := ref.DrawRect(*src.canvas.vipsRGBA(), 0, 0, src.canvasW, src.canvasH, true); err != nil {
		ref.Close()
		return nil, *stats, wrap("canvas", ErrInvalidDimensions, err)
	}
	if src.canvas.A < 255 {
		if err := ref.AddAlpha(); err != nil {
			ref.Close()
			return nil, *stats, wrap("canvas", ErrInvalidDimensions, err)
		}
	}
	stats.InputFormat = FormatPNG
	return ref, *stats, nil
}

func loadStack(ctx context.Context, src source, limits Limits, stats *Stats) (*vips.ImageRef, Stats, error) {
	refs, err := renderChildren(ctx, src.children, limits, stats)
	if err != nil {
		return nil, *stats, err
	}
	base := refs[0]
	dir := vips.DirectionHorizontal
	if src.dir == stackVertical {
		dir = vips.DirectionVertical
	}
	for _, next := range refs[1:] {
		if err := base.Join(next, dir); err != nil {
			closeRefs(refs)
			return nil, *stats, wrap("stack", ErrInvalidDimensions, err)
		}
		next.Close()
	}
	return base, *stats, nil
}

func loadGrid(ctx context.Context, src source, limits Limits, stats *Stats) (*vips.ImageRef, Stats, error) {
	refs, err := renderChildren(ctx, src.children, limits, stats)
	if err != nil {
		return nil, *stats, err
	}
	base := refs[0]
	rest := refs[1:]
	across := src.across
	if across < 1 {
		across = len(refs)
	}
	if err := base.ArrayJoin(rest, across); err != nil {
		closeRefs(refs)
		return nil, *stats, wrap("grid", ErrInvalidDimensions, err)
	}
	for _, ref := range rest {
		ref.Close()
	}
	return base, *stats, nil
}

func renderChildren(ctx context.Context, children []Image, limits Limits, stats *Stats) ([]*vips.ImageRef, error) {
	if len(children) == 0 {
		return nil, wrap("composite", ErrInvalidPipeline, errString("no images"))
	}
	refs := make([]*vips.ImageRef, 0, len(children))
	for _, child := range children {
		if len(child.st.variants) > 0 {
			closeRefs(refs)
			return nil, wrap("composite", ErrInvalidPipeline, errString("child variants are not supported"))
		}
		child.st.limits = limits
		child.st.limitsSet = true
		ref, st, err := child.render(ctx)
		stats.InputBytes += st.InputBytes
		if err != nil {
			closeRefs(refs)
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func closeRefs(refs []*vips.ImageRef) {
	for _, ref := range refs {
		if ref != nil {
			ref.Close()
		}
	}
}
