package vips

import (
	"testing"
)

func FuzzDetermineImageType(f *testing.F) {
	f.Add([]byte(nil))
	f.Add([]byte("\xFF\xD8\xFF\xD9"))
	f.Add([]byte("\x89PNG\r\n\x1a\n"))
	f.Add([]byte("GIF89a"))
	f.Add([]byte("RIFF\x00\x00\x00\x00WEBP"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 64 {
			data = data[:64]
		}
		got := DetermineImageType(data)
		if _, ok := ImageTypes[got]; !ok && got != ImageTypeUnknown {
			t.Fatalf("DetermineImageType returned undocumented type %d", got)
		}
	})
}

func FuzzLoadAndResize(f *testing.F) {
	f.Add([]byte(nil))
	f.Add([]byte("\xFF\xD8\xFF\xD9"))
	f.Add([]byte("not an image"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 32<<10 {
			data = data[:32<<10]
		}
		if err := Startup(nil); err != nil {
			t.Fatal(err)
		}
		img, err := LoadImageFromBuffer(data, NewImportParams())
		if err != nil {
			return
		}
		defer img.Close()
		if img.Width() <= 0 || img.Height() <= 0 || img.Width() > 4096 || img.Height() > 4096 {
			return
		}
		_ = img.Resize(0.5, KernelLanczos3)
		_, _, _ = img.ExportJpeg(NewJpegExportParams())
	})
}
