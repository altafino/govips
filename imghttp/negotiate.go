package imghttp

import (
	"sort"
	"strconv"
	"strings"

	"github.com/altafino/govips/v2/img"
)

// Negotiate picks the first writable image type in Accept order.
// q values are honored. An empty Accept header returns JPEG when it can
// be written, then PNG.
func Negotiate(accept string) (img.Format, bool) {
	type choice struct {
		format img.Format
		q      float64
		index  int
	}
	var choices []choice
	if strings.TrimSpace(accept) == "" {
		if img.CanWrite(img.FormatJPEG) {
			return img.FormatJPEG, true
		}
		if img.CanWrite(img.FormatPNG) {
			return img.FormatPNG, true
		}
		return 0, false
	}
	parts := strings.Split(accept, ",")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		q := 1.0
		mime := part
		if semi := strings.Index(part, ";"); semi >= 0 {
			mime = strings.TrimSpace(part[:semi])
			for _, param := range strings.Split(part[semi+1:], ";") {
				param = strings.TrimSpace(param)
				if strings.HasPrefix(param, "q=") {
					if v, err := strconv.ParseFloat(strings.TrimPrefix(param, "q="), 64); err == nil {
						q = v
					}
				}
			}
		}
		if q <= 0 {
			continue
		}
		if f, ok := formatForMIME(mime); ok && (mime == "*/*" || mime == "image/*" || img.CanWrite(f)) {
			choices = append(choices, choice{format: f, q: q, index: i})
		}
	}
	if len(choices) == 0 {
		return 0, false
	}
	sort.SliceStable(choices, func(i, j int) bool {
		if choices[i].q == choices[j].q {
			return choices[i].index < choices[j].index
		}
		return choices[i].q > choices[j].q
	})
	return choices[0].format, true
}

func formatForMIME(mime string) (img.Format, bool) {
	switch strings.ToLower(mime) {
	case "image/jpeg", "image/jpg", "image/*", "*/*":
		return img.FormatJPEG, true
	case "image/png":
		return img.FormatPNG, true
	case "image/webp":
		return img.FormatWebP, true
	case "image/avif":
		return img.FormatAVIF, true
	case "image/gif":
		return img.FormatGIF, true
	case "image/tiff":
		return img.FormatTIFF, true
	case "image/heif", "image/heic":
		return img.FormatHEIF, true
	case "image/jxl":
		return img.FormatJXL, true
	default:
		return 0, false
	}
}
