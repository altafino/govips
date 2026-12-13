package img

import (
	"context"
	"encoding/base64"
	stdimage "image"
	"io"
	"os"
	"strings"

	"github.com/altafino/govips/v2/vips"
)

// Image is a source bound to an immutable operation list.
// Methods return a new Image. Pixels are read at the terminal call.
type Image struct {
	stream[Image]
}

// imageDone rebuilds an Image from state. It is a package function, not a
// closure, so each fluent step does not allocate one.
// BenchmarkThumbnailImg, six runs: 101 to 93 allocs/op and 5.46 KiB to 5.29 KiB.
// Time stayed at 4.94 ms/op (benchstat p=0.937).
func imageDone(st state) Image {
	im := Image{}
	im.st = st
	im.done = imageDone
	return im
}

func newImage(src source, st state) Image {
	st.src = src
	return imageDone(st)
}

// FromBytes decodes a compressed image buffer at the terminal call.
// The slice is not copied and must not be mutated until that call returns.
func FromBytes(data []byte) Image {
	st := state{}
	if len(data) == 0 {
		st.fail(wrap("FromBytes", ErrInvalidInput, errString("empty buffer")))
	}
	return newImage(source{kind: srcBytes, data: data}, st)
}

// FromFile decodes a filesystem path at the terminal call.
func FromFile(path string) Image {
	st := state{}
	if strings.TrimSpace(path) == "" {
		st.fail(wrap("FromFile", ErrInvalidInput, errString("empty path")))
	}
	return newImage(source{kind: srcFile, path: path}, st)
}

// FromReader decodes r at the terminal call.
// A sequential plan streams a non-seekable reader. Random-access plans
// buffer it up to MaxInputBytes. See Explain.
func FromReader(r io.Reader) Image {
	st := state{}
	if r == nil {
		st.fail(wrap("FromReader", ErrInvalidInput, errString("nil reader")))
	}
	return newImage(source{kind: srcReader, reader: r}, st)
}

// FromImage adopts a standard image. The pixels are already decoded.
func FromImage(im stdimage.Image) Image {
	st := state{}
	if im == nil {
		st.fail(wrap("FromImage", ErrInvalidInput, errString("nil image")))
	}
	return newImage(source{kind: srcGoImage, goImage: im}, st)
}

// FromBase64 decodes standard base64, including a data URL prefix.
func FromBase64(encoded string) Image {
	raw := encoded
	if strings.HasPrefix(encoded, "data:") {
		i := strings.Index(encoded, ",")
		if i < 0 {
			st := state{}
			st.fail(wrap("FromBase64", ErrInvalidInput, errString("data URL has no payload")))
			return newImage(source{}, st)
		}
		raw = encoded[i+1:]
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(raw)
	}
	if err != nil {
		st := state{}
		st.fail(wrap("FromBase64", ErrInvalidInput, err))
		return newImage(source{}, st)
	}
	return FromBytes(data)
}

// FromDataURL decodes a data URL. The payload must be base64.
func FromDataURL(url string) Image {
	if !strings.HasPrefix(url, "data:") {
		st := state{}
		st.fail(wrap("FromDataURL", ErrInvalidInput, errString("missing data: prefix")))
		return newImage(source{}, st)
	}
	return FromBase64(url)
}

// FromVips copies ref at execution time and never closes ref.
// ref must stay open until the terminal call returns.
func FromVips(ref *vips.ImageRef) Image {
	st := state{}
	if ref == nil {
		st.fail(wrap("FromVips", ErrInvalidInput, errString("nil ImageRef")))
	}
	return newImage(source{kind: srcVips, vips: ref}, st)
}

// WithContext stores ctx. Cancellation is checked between operations.
// A nil context uses context.Background. A limit timeout is applied on top.
func (s stream[T]) WithContext(ctx context.Context) T {
	return s.call(func(st *state) { st.ctx = ctx })
}

// Limits replaces the processing limits. Zero fields keep DefaultLimits
// for that field. The result is clamped to the hard ceiling.
func (s stream[T]) Limits(l Limits) T {
	return s.call(func(st *state) {
		st.limits = l
		st.limitsSet = true
	})
}

// WithObserver receives processing events. A nil observer disables them.
// The callback runs on the processing goroutine and must not retain the
// ImageRef. img does not import a metrics library.
func (s stream[T]) WithObserver(o Observer) T {
	return s.call(func(st *state) { st.observer = o })
}

// EffectiveLimits returns the limits this chain will enforce.
func (im Image) EffectiveLimits() Limits { return im.st.effectiveLimits() }

// Bytes encodes the pipeline.
func (im Image) Bytes() ([]byte, error) {
	buf, _, err := im.BytesWithStats()
	return buf, err
}

// BytesWithStats encodes the pipeline and returns measured stats.
// On failure the buffer is nil and stats may be partial.
func (im Image) BytesWithStats() ([]byte, Stats, error) {
	if len(im.st.variants) > 0 {
		return nil, Stats{}, wrap("Bytes", ErrInvalidPipeline, errString("use Execute for variants"))
	}
	ref, stats, err := im.render(im.st.ctx)
	if err != nil {
		return nil, stats, err
	}
	defer ref.Close()
	buf, err := encodeImage(ref, im.st, &stats)
	if err != nil {
		return nil, stats, err
	}
	return buf, stats, nil
}

// Save writes the encoded image to path and creates or truncates the file.
func (im Image) Save(path string) error {
	if strings.TrimSpace(path) == "" {
		return wrap("Save", ErrInvalidInput, errString("empty path"))
	}
	buf, _, err := im.BytesWithStats()
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return wrap("Save", ErrEncodeFailed, err)
	}
	return nil
}

// WriteTo writes the encoded image to w and returns the number of bytes.
// MaxFileSize encodes to a buffer first so the size can be checked.
// Other chains use a streaming saver when the format has one.
func (im Image) WriteTo(w io.Writer) (int64, error) {
	if w == nil {
		return 0, wrap("WriteTo", ErrInvalidInput, errString("nil writer"))
	}
	if len(im.st.variants) > 0 {
		return 0, wrap("WriteTo", ErrInvalidPipeline, errString("use Execute for variants"))
	}
	if im.st.maxSize > 0 || im.st.qmin > 0 {
		buf, _, err := im.BytesWithStats()
		if err != nil {
			return 0, err
		}
		n, err := w.Write(buf)
		if err != nil {
			return int64(n), wrap("WriteTo", ErrEncodeFailed, err)
		}
		return int64(n), nil
	}
	ref, _, err := im.render(im.st.ctx)
	if err != nil {
		return 0, err
	}
	defer ref.Close()
	cw := &countingWriter{w: w}
	if err := encodeToWriter(ref, im.st, cw); err != nil {
		return cw.n, err
	}
	return cw.n, nil
}

// Image renders an 8-bit sRGB image.Image. This decodes pixels.
func (im Image) Image() (stdimage.Image, error) {
	ref, _, err := im.render(im.st.ctx)
	if err != nil {
		return nil, err
	}
	defer ref.Close()
	out, err := ref.ToGoImage()
	if err != nil {
		return nil, wrap("Image", ErrEncodeFailed, err)
	}
	return out, nil
}

// Metadata reads header fields. It does not encode and does not run
// geometry. Orientation and page count come from the loader metadata.
func (im Image) Metadata() (Metadata, error) {
	info, err := im.Info()
	if err != nil {
		return Metadata{}, err
	}
	return info.Metadata, nil
}

// Info reads header fields plus EXIF, ICC, and GPS when the loader exposes them.
// Pixel operations in the chain are not applied. Frame selection is.
func (im Image) Info() (Info, error) {
	if im.st.err != nil {
		return Info{}, im.st.err
	}
	ref, stats, err := im.loadOnly(im.st.ctx)
	if err != nil {
		return Info{}, err
	}
	defer ref.Close()
	return readInfo(ref, stats.InputBytes), nil
}

// Execute runs the chain. Without variants the result has one entry.
// With variants the source is loaded once. Best-effort keeps going after a
// variant error. FailFast stops scheduling further variants. An error is
// returned when the source fails or every variant fails.
func (im Image) Execute() ([]Result, error) {
	if len(im.st.variants) == 0 {
		buf, stats, err := im.BytesWithStats()
		if err != nil {
			return nil, err
		}
		return []Result{{Bytes: buf, Stats: stats}}, nil
	}
	return im.executeVariants()
}

// Vips renders a new *vips.ImageRef. The caller must Close it.
// The reference passed to FromVips is not closed.
func (im Image) Vips() (*vips.ImageRef, error) {
	ref, _, err := im.render(im.st.ctx)
	if err != nil {
		return nil, err
	}
	return ref, nil
}

// Explain returns the execution plan without decoding pixels.
func (im Image) Explain() (Plan, error) {
	if im.st.err != nil {
		return Plan{}, im.st.err
	}
	return compile(im.st.src, im.st, true).plan(im.st.src, im.st), nil
}

// Negotiated reports whether AutoFormat is still selecting the container.
func (im Image) Negotiated() bool { return im.st.autoFormat && !im.st.formatSet }

type errString string

func (e errString) Error() string { return string(e) }

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
