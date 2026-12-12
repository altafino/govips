package imghttp

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/altafino/govips/v2/img"
)

func TestNegotiateTable(t *testing.T) {
	cases := []string{
		"",
		"image/png",
		"image/avif;q=0.9, image/jpeg",
		"image/gif, image/tiff;q=0",
		"text/plain",
		"*/*",
		"image/heic, image/jxl;q=0.2",
	}
	for _, h := range cases {
		_, _ = Negotiate(h)
	}
}

func TestRequestWrappersAndEdges(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(pngBody(t)))
	q := FromRequest(req).CacheControl("").DisableETag()
	recv := reflect.ValueOf(q)
	typ := recv.Type()
	for i := 0; i < typ.NumMethod(); i++ {
		m := typ.Method(i)
		if m.Type.NumOut() != 1 || m.Type.Out(0) != typ {
			continue
		}
		args := []reflect.Value{recv}
		for a := 1; a < m.Type.NumIn(); a++ {
			args = append(args, sampleArg(m.Type.In(a)))
		}
		if m.Type.IsVariadic() {
			m.Func.CallSlice(args)
			continue
		}
		m.Func.Call(args)
	}
	rec := httptest.NewRecorder()
	if err := FromRequest(nil).Respond(rec); err == nil {
		t.Fatal("nil request")
	}
	bad := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte("nope")))
	rec = httptest.NewRecorder()
	_ = FromRequest(bad).PNG().Respond(rec)
	q2 := FromRequest(httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(pngBody(t))))
	q2 = q2.WithContext(context.Background()).Limits(img.ServerLimits()).Fit(4, 4).JPEG(70)
	rec = httptest.NewRecorder()
	if err := q2.DisableETag().CacheControl("no-store").Respond(rec); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func sampleArg(t reflect.Type) reflect.Value {
	switch t {
	case reflect.TypeOf(img.Color{}):
		return reflect.ValueOf(img.RGB(1, 2, 3))
	case reflect.TypeOf(img.Gravity(0)):
		return reflect.ValueOf(img.Center)
	case reflect.TypeOf(img.Kernel(0)):
		return reflect.ValueOf(img.KernelNearest)
	case reflect.TypeOf(img.Format(0)):
		return reflect.ValueOf(img.FormatPNG)
	case reflect.TypeOf(img.Pipeline{}):
		return reflect.ValueOf(img.NewPipeline())
	case reflect.TypeOf(img.Watermark{}):
		return reflect.ValueOf(img.TextWatermark("a"))
	case reflect.TypeOf(img.Limits{}):
		return reflect.ValueOf(img.ServerLimits())
	case reflect.TypeOf(img.JPEGOptions{}):
		return reflect.ValueOf(img.JPEGOptions{Quality: 70})
	case reflect.TypeOf(img.PNGOptions{}):
		return reflect.ValueOf(img.PNGOptions{Compression: 2})
	case reflect.TypeOf(img.WebPOptions{}):
		return reflect.ValueOf(img.WebPOptions{Quality: 70, Effort: 1})
	case reflect.TypeOf(img.AVIFOptions{}):
		return reflect.ValueOf(img.AVIFOptions{Quality: 50, Effort: 1})
	case reflect.TypeOf(img.GIFOptions{}):
		return reflect.ValueOf(img.GIFOptions{Effort: 1})
	case reflect.TypeOf(img.TIFFOptions{}):
		return reflect.ValueOf(img.TIFFOptions{Quality: 70})
	case reflect.TypeOf(img.HEIFOptions{}):
		return reflect.ValueOf(img.HEIFOptions{Quality: 50, Effort: 1})
	case reflect.TypeOf(img.JXLOptions{}):
		return reflect.ValueOf(img.JXLOptions{Quality: 50, Effort: 1})
	case reflect.TypeOf(img.Blend(0)):
		return reflect.ValueOf(img.BlendOver)
	}
	switch t.Kind() {
	case reflect.Int:
		return reflect.ValueOf(8).Convert(t)
	case reflect.Float64:
		return reflect.ValueOf(1.0)
	case reflect.String:
		return reflect.ValueOf("x")
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Int {
			return reflect.ValueOf([]int{10})
		}
		if t.Elem().Kind() == reflect.Float64 {
			return reflect.ValueOf([]float64{1, 0, 0, 1})
		}
		if t.Elem().Kind() == reflect.Slice {
			return reflect.ValueOf([][]float64{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}})
		}
		if t.Elem() == reflect.TypeOf(img.Branch{}) {
			return reflect.ValueOf([]img.Branch{img.Variant("a")})
		}
	case reflect.Array:
		if t == reflect.TypeOf([4]img.Point{}) {
			return reflect.ValueOf([4]img.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}})
		}
	case reflect.Interface:
		return reflect.Zero(t)
	}
	if t == reflect.TypeOf((*context.Context)(nil)).Elem() {
		return reflect.ValueOf(context.Background())
	}
	if t == reflect.TypeOf((*img.Observer)(nil)).Elem() {
		return reflect.Zero(t)
	}
	return reflect.Zero(t)
}

func pngBody(t *testing.T) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 6, 6))
	im.SetNRGBA(0, 0, color.NRGBA{A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
