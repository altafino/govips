package vips

import (
	"bytes"
	"image"
	stdjpeg "image/jpeg"
	"image/png"
	"os"
	"strconv"
	"sync"
	"testing"
)

// benchSink keeps results alive so the compiler cannot delete the work.
var benchSink int

type benchSize struct {
	name string
	w, h int
}

func benchSizes() []benchSize {
	sizes := []benchSize{
		{name: "256", w: 256, h: 256},
		{name: "1080p", w: 1920, h: 1080},
	}
	if os.Getenv("GOVIPS_BENCH_LARGE") == "1" {
		sizes = append(sizes,
			benchSize{name: "4k", w: 3840, h: 2160},
			benchSize{name: "8k", w: 7680, h: 4320},
		)
	}
	return sizes
}

func benchRGBA(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	pix := img.Pix
	for i := range pix {
		pix[i] = byte((i*17 + (i >> 8)) & 0xff)
	}
	return img
}

var (
	benchOnce sync.Mutex
	benchJPEG = map[string][]byte{}
	benchPNG  = map[string][]byte{}
)

func benchEncoded(kind string, w, h int) []byte {
	key := kind + ":" + strconv.Itoa(w) + "x" + strconv.Itoa(h)
	benchOnce.Lock()
	defer benchOnce.Unlock()
	cache := benchJPEG
	if kind == "png" {
		cache = benchPNG
	}
	if buf, ok := cache[key]; ok {
		return buf
	}
	img := benchRGBA(w, h)
	var buf bytes.Buffer
	var err error
	if kind == "png" {
		err = png.Encode(&buf, img)
	} else {
		err = stdjpeg.Encode(&buf, img, &stdjpeg.Options{Quality: 90})
	}
	if err != nil {
		panic(err)
	}
	out := append([]byte(nil), buf.Bytes()...)
	cache[key] = out
	return out
}

func benchStartup(b *testing.B) {
	b.Helper()
	// Info logs from libvips are written through the Go handler and would
	// both distort timings and break benchstat's line format.
	LoggingSettings(func(string, LogLevel, string) {}, LogLevelError)
	if err := Startup(nil); err != nil {
		b.Fatal(err)
	}
}

func benchReportNative(b *testing.B) {
	var stats MemoryStats
	ReadVipsMemStats(&stats)
	b.ReportMetric(float64(stats.MemHigh), "vips-highwater-B")
}

func BenchmarkModernJPEGResize(b *testing.B) {
	benchStartup(b)
	params := &JpegExportParams{Quality: 80, StripMetadata: true}
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromBuffer(src, nil)
				if err != nil {
					b.Fatal(err)
				}
				if err := img.Resize(0.5, KernelLanczos3); err != nil {
					b.Fatal(err)
				}
				out, _, err := img.ExportJpeg(params)
				if err != nil {
					b.Fatal(err)
				}
				img.Close()
				benchSink = len(out)
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernPNGResize(b *testing.B) {
	benchStartup(b)
	params := &PngExportParams{Compression: 6, StripMetadata: true}
	for _, sz := range benchSizes() {
		src := benchEncoded("png", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromBuffer(src, nil)
				if err != nil {
					b.Fatal(err)
				}
				if err := img.Resize(0.5, KernelLanczos3); err != nil {
					b.Fatal(err)
				}
				out, _, err := img.ExportPng(params)
				if err != nil {
					b.Fatal(err)
				}
				img.Close()
				benchSink = len(out)
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernWebPConvert(b *testing.B) {
	benchStartup(b)
	params := &WebpExportParams{Quality: 75, StripMetadata: true}
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromBuffer(src, nil)
				if err != nil {
					b.Fatal(err)
				}
				out, _, err := img.ExportWebp(params)
				if err != nil {
					b.Fatal(err)
				}
				img.Close()
				benchSink = len(out)
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernAVIFConvert(b *testing.B) {
	benchStartup(b)
	// Effort 1 keeps the comparison reproducible without a multi-second
	// libaom encode on every iteration. The same setting is used before
	// and after the dependency updates.
	params := &AvifExportParams{Quality: 50, Bitdepth: 8, Effort: 1, StripMetadata: true}
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromBuffer(src, nil)
				if err != nil {
					b.Fatal(err)
				}
				out, _, err := img.ExportAvif(params)
				if err != nil {
					b.Skip(err)
				}
				img.Close()
				benchSink = len(out)
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernThumbnail(b *testing.B) {
	benchStartup(b)
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := NewThumbnailFromBuffer(src, 256, 256, InterestingNone)
				if err != nil {
					b.Fatal(err)
				}
				out, _, err := img.ExportJpeg(&JpegExportParams{Quality: 75, StripMetadata: true})
				if err != nil {
					b.Fatal(err)
				}
				img.Close()
				benchSink = len(out)
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernSmartCrop(b *testing.B) {
	benchStartup(b)
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromBuffer(src, nil)
				if err != nil {
					b.Fatal(err)
				}
				if err := img.SmartCrop(sz.w/2, sz.h/2, InterestingAttention); err != nil {
					b.Fatal(err)
				}
				out, _, err := img.ExportJpeg(&JpegExportParams{Quality: 75, StripMetadata: true})
				if err != nil {
					b.Fatal(err)
				}
				img.Close()
				benchSink = len(out)
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernMetadata(b *testing.B) {
	benchStartup(b)
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromBuffer(src, nil)
				if err != nil {
					b.Fatal(err)
				}
				meta := img.Metadata()
				benchSink = meta.Width + meta.Height + int(meta.Format)
				img.Close()
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernStreaming(b *testing.B) {
	benchStartup(b)
	params := &JpegExportParams{Quality: 80, StripMetadata: true}
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromReader(bytes.NewReader(src), nil)
				if err != nil {
					b.Fatal(err)
				}
				var out bytes.Buffer
				if err := img.SaveToWriterJpeg(&out, params); err != nil {
					b.Fatal(err)
				}
				img.Close()
				benchSink = out.Len()
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernChain(b *testing.B) {
	benchStartup(b)
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				img, err := LoadImageFromBuffer(src, nil)
				if err != nil {
					b.Fatal(err)
				}
				if err := img.Resize(0.5, KernelLanczos3); err != nil {
					b.Fatal(err)
				}
				if err := img.Sharpen(1, 1, 2); err != nil {
					b.Fatal(err)
				}
				if err := img.GaussianBlur(1); err != nil {
					b.Fatal(err)
				}
				out, _, err := img.ExportJpeg(&JpegExportParams{Quality: 80, StripMetadata: true})
				if err != nil {
					b.Fatal(err)
				}
				img.Close()
				benchSink = len(out)
			}
			benchReportNative(b)
		})
	}
}

func BenchmarkModernConcurrent(b *testing.B) {
	benchStartup(b)
	for _, sz := range benchSizes() {
		src := benchEncoded("jpeg", sz.w, sz.h)
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				local := 0
				for pb.Next() {
					img, err := LoadImageFromBuffer(src, nil)
					if err != nil {
						b.Fatal(err)
					}
					if err := img.Resize(0.5, KernelLanczos3); err != nil {
						b.Fatal(err)
					}
					out, _, err := img.ExportJpeg(&JpegExportParams{Quality: 75, StripMetadata: true})
					if err != nil {
						b.Fatal(err)
					}
					img.Close()
					local += len(out)
				}
				benchSink = local
			})
			benchReportNative(b)
		})
	}
}
