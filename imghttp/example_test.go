package imghttp_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"

	"github.com/altafino/govips/v2/imghttp"
)

func Example_upload() {
	im := image.NewNRGBA(image.Rect(0, 0, 12, 8))
	im.SetNRGBA(1, 1, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	var body bytes.Buffer
	if err := png.Encode(&body, im); err != nil {
		panic(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/t", bytes.NewReader(body.Bytes()))
	req.Header.Set("Accept", "image/png")
	rec := httptest.NewRecorder()
	if err := imghttp.FromRequest(req).Fit(8, 8).AutoFormat().Respond(rec); err != nil {
		panic(err)
	}
	fmt.Println(rec.Code == http.StatusOK)
	// Output:
	// true
}
