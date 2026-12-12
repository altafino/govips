package vips

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	stdjpeg "image/jpeg"
	"io"
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	LoggingSettings(func(string, LogLevel, string) {}, LogLevelError)
}

func TestLoad_EmptyAndInvalidInput(t *testing.T) {
	require.NoError(t, Startup(nil))

	_, err := LoadImageFromBuffer(nil, nil)
	require.True(t, errors.Is(err, ErrUnsupportedImageFormat))

	_, err = LoadImageFromBuffer([]byte{}, NewImportParams())
	require.True(t, errors.Is(err, ErrUnsupportedImageFormat))

	_, err = LoadImageFromBuffer([]byte("this is not an image"), nil)
	require.Error(t, err)

	_, err = LoadThumbnailFromBuffer(nil, 16, 16, InterestingNone, SizeBoth, nil)
	require.Error(t, err)

	_, err = LoadThumbnailFromBuffer([]byte{}, 16, 16, InterestingNone, SizeBoth, NewImportParams())
	require.Error(t, err)

	_, err = NewThumbnailFromBuffer([]byte{0x00, 0x01, 0x02}, 8, 8, InterestingCentre)
	require.Error(t, err)
}

func TestImageRef_ClosedRejectsFurtherUse(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	img.Close()
	img.Close()

	_, _, err = img.ExportJpeg(nil)
	require.True(t, errors.Is(err, ErrImageClosed))

	_, _, err = img.ExportPng(nil)
	require.True(t, errors.Is(err, ErrImageClosed))

	err = img.Resize(0.5, KernelLanczos3)
	require.True(t, errors.Is(err, ErrImageClosed))
}

func TestImageRef_InvalidGeometry(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer img.Close()

	err = img.ExtractArea(0, 0, 0, 10)
	require.Error(t, err)

	err = img.ExtractArea(-1, 0, 10, 10)
	require.Error(t, err)

	err = img.ExtractArea(0, 0, img.Width()+10, 10)
	require.Error(t, err)
}

func TestLoadThumbnail_FailOnErrorRejectsTruncatedPNG(t *testing.T) {
	require.NoError(t, Startup(nil))

	raw := truncatedPNG(t)
	strict := NewImportParams()
	strict.FailOnError.Set(true)

	// PNG load is lazy: the buffer is accepted and the truncated IDAT
	// fails when pixels are evaluated. Thumbnail evaluates during the
	// call, which is the path libvips 8.19 regressed (issue #565).
	direct, err := LoadImageFromBuffer(raw, strict)
	require.NoError(t, err)
	_, _, err = direct.ExportPng(NewPngExportParams())
	direct.Close()
	require.Error(t, err)

	// Ask for a size near the source so the loader has to read the
	// truncated scanlines. A tiny thumbnail can succeed from the
	// intact prefix alone.
	// Thumbnail construction is lazy. libvips 8.19 applies the operation's
	// fail_on when pixels are computed and ignores a legacy fail=true
	// option string unless fail_on itself is WARNING (upstream issue #565).
	thumb, err := LoadThumbnailFromBuffer(raw, 32, 32, InterestingNone, SizeDown, strict)
	require.NoError(t, err)
	_, _, err = thumb.ExportJpeg(NewJpegExportParams())
	thumb.Close()
	require.Error(t, err)

	loose := NewImportParams()
	loose.FailOnError.Set(false)
	thumb, err = LoadThumbnailFromBuffer(raw, 32, 32, InterestingNone, SizeDown, loose)
	require.NoError(t, err)
	out, _, err := thumb.ExportJpeg(NewJpegExportParams())
	thumb.Close()
	require.NoError(t, err)
	assert.NotEmpty(t, out)
}

func TestIndependentImagesInParallel(t *testing.T) {
	require.NoError(t, Startup(nil))

	src, err := os.ReadFile(resources + "png-24bit.png")
	require.NoError(t, err)

	const workers = 8
	errCh := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			img, err := LoadImageFromBuffer(src, nil)
			if err != nil {
				errCh <- err
				return
			}
			defer img.Close()
			if err := img.Resize(0.5, KernelLanczos3); err != nil {
				errCh <- err
				return
			}
			if err := img.GaussianBlur(0.5); err != nil {
				errCh <- err
				return
			}
			out, _, err := img.ExportPng(nil)
			if err != nil {
				errCh <- err
				return
			}
			if len(out) == 0 {
				errCh <- errors.New("empty export")
			}
		})
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.NoError(t, err)
	}
}

func TestStreaming_NonSeekableAndInterrupted(t *testing.T) {
	require.NoError(t, Startup(nil))

	src, err := os.ReadFile(resources + "png-24bit.png")
	require.NoError(t, err)

	img, err := LoadImageFromReader(bytes.NewReader(src), nil)
	require.NoError(t, err)
	var buf bytes.Buffer
	require.NoError(t, img.SaveToWriterPng(&buf, nil))
	img.Close()
	assert.NotEmpty(t, buf.Bytes())

	reloaded, err := NewImageFromBuffer(buf.Bytes())
	require.NoError(t, err)
	reloaded.Close()

	_, err = LoadImageFromReader(&shortReader{left: 16, err: io.ErrUnexpectedEOF}, nil)
	require.Error(t, err)

	img, err = NewImageFromBuffer(src)
	require.NoError(t, err)
	defer img.Close()
	err = img.SaveToWriterJpeg(&failWriter{}, NewJpegExportParams())
	require.Error(t, err)
}

func TestRepeatedProcessingReleasesImages(t *testing.T) {
	require.NoError(t, Startup(nil))

	before := OpenImageRefs()
	src, err := os.ReadFile(resources + "jpg-24bit.jpg")
	if err != nil {
		src, err = os.ReadFile(resources + "png-24bit.png")
	}
	require.NoError(t, err)

	for range 20 {
		img, err := LoadImageFromBuffer(src, nil)
		require.NoError(t, err)
		require.NoError(t, img.AutoRotate())
		require.NoError(t, img.Resize(0.25, KernelLanczos3))
		_, _, err = img.ExportJpeg(NewJpegExportParams())
		require.NoError(t, err)
		img.Close()
	}
	assert.Equal(t, before, OpenImageRefs())
}

type shortReader struct {
	left int
	err  error
}

func (r *shortReader) Read(p []byte) (int, error) {
	if r.left <= 0 {
		return 0, r.err
	}
	n := min(len(p), r.left)
	for i := 0; i < n; i++ {
		p[i] = 0
	}
	r.left -= n
	if r.left == 0 {
		return n, r.err
	}
	return n, nil
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return 0, errors.New("writer failed")
}

func truncatedPNG(t *testing.T) []byte {
	t.Helper()
	const w, h = 64, 64
	var raw bytes.Buffer
	for y := range h {
		raw.WriteByte(0) // filter none
		for x := range w * 3 {
			raw.WriteByte(byte((x + y) % 256))
		}
	}
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	_, err := zw.Write(raw.Bytes())
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	idat := compressed.Bytes()
	idat = idat[:len(idat)/3]

	chunk := func(tag string, data []byte) []byte {
		buf := make([]byte, 4+4+len(data)+4)
		binary.BigEndian.PutUint32(buf[0:4], uint32(len(data)))
		copy(buf[4:8], tag)
		copy(buf[8:], data)
		sum := crc32.ChecksumIEEE(buf[4 : 8+len(data)])
		binary.BigEndian.PutUint32(buf[8+len(data):], sum)
		return buf
	}
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8] = 8
	ihdr[9] = 2
	return append(append([]byte("\x89PNG\r\n\x1a\n"), chunk("IHDR", ihdr)...), chunk("IDAT", idat)...)
}

func TestFormatRoundTripSmoke(t *testing.T) {
	require.NoError(t, Startup(nil))

	src := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for i := range src.Pix {
		src.Pix[i] = byte(i)
	}
	var jpegBuf bytes.Buffer
	require.NoError(t, stdjpeg.Encode(&jpegBuf, src, &stdjpeg.Options{Quality: 90}))

	img, err := NewImageFromBuffer(jpegBuf.Bytes())
	require.NoError(t, err)
	defer img.Close()
	assert.Equal(t, 32, img.Width())
	assert.Equal(t, 24, img.Height())

	if _, _, err := img.ExportWebp(NewWebpExportParams()); err != nil {
		t.Logf("webp export unavailable: %v", err)
	}
	if _, _, err := img.ExportAvif(&AvifExportParams{Quality: 40, Bitdepth: 8, Effort: 1}); err != nil {
		t.Logf("avif export unavailable: %v", err)
	}
}
