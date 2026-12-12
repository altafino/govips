package imghttp

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/altafino/govips/v2/img"
)

func TestRespondAndNegotiate(t *testing.T) {
	if f, ok := Negotiate("image/webp, image/jpeg;q=0.5"); !ok || f != img.FormatWebP && img.CanWrite(img.FormatWebP) {
		if img.CanWrite(img.FormatWebP) && f != img.FormatWebP {
			t.Fatalf("got %s", f)
		}
	}
	im := image.NewNRGBA(image.Rect(0, 0, 12, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			im.SetNRGBA(x, y, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
		}
	}
	var body bytes.Buffer
	if err := png.Encode(&body, im); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/img", bytes.NewReader(body.Bytes()))
	req.Header.Set("Accept", "image/webp, image/jpeg;q=0.2")
	rec := httptest.NewRecorder()
	err := FromRequest(req).Fit(8, 8).AutoFormat().Respond(rec)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.Bytes())
	}
	if rec.Header().Get("ETag") == "" || rec.Header().Get("Content-Type") == "" {
		t.Fatalf("headers %#v", rec.Header())
	}
	req2 := httptest.NewRequest(http.MethodPost, "/img", bytes.NewReader(body.Bytes()))
	req2.Header.Set("Accept", "image/webp, image/jpeg;q=0.2")
	req2.Header.Set("If-None-Match", rec.Header().Get("ETag"))
	rec2 := httptest.NewRecorder()
	if err := FromRequest(req2).Fit(8, 8).AutoFormat().Respond(rec2); err != nil {
		t.Fatal(err)
	}
	if rec2.Code != http.StatusNotModified {
		t.Fatalf("status %d", rec2.Code)
	}
}

func TestBodyLimit(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/img", bytes.NewReader([]byte("0123456789")))
	rec := httptest.NewRecorder()
	err := FromRequest(req).Limits(img.Limits{MaxInputBytes: 4}).PNG().Respond(rec)
	if err == nil || rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("err %v code %d", err, rec.Code)
	}
}
