package vips

// #include "image.h"
import "C"

import (
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
)

// Adopt moves other's libvips image into r and drops other.
// other must not be used after Adopt. The caller's original ImageRef,
// if it is a different value, is not closed.
func (r *ImageRef) Adopt(other *ImageRef) {
	if r == nil || other == nil || other.image == nil {
		return
	}
	img := other.image
	other.image = nil
	openImageRefs.Add(-1)
	other.Close()
	r.setImage(img)
	if other.format != ImageTypeUnknown {
		r.format = other.format
	}
	if other.originalFormat != ImageTypeUnknown {
		r.originalFormat = other.originalFormat
	}
}

// Affine applies a 2D affine transform. matrix is either
// [a, b, c, d] or [a, b, c, d, tx, ty], matching vips_affine.
// background is used for new pixels. A nil background leaves the
// libvips default. No new C symbols are introduced; this calls the
// generated affine operation.
func (r *ImageRef) Affine(matrix []float64, background *Color) error {
	if r == nil || r.image == nil {
		return ErrImageClosed
	}
	if len(matrix) != 4 && len(matrix) != 6 {
		return fmt.Errorf("affine matrix must have 4 or 6 elements, got %d", len(matrix))
	}
	var opts *AffineOptions
	if background != nil {
		opts = &AffineOptions{Background: []float64{
			float64(background.R), float64(background.G), float64(background.B),
		}}
	}
	out, err := vipsGenAffine(r.image, matrix, opts)
	if err != nil {
		return err
	}
	r.setImage(out)
	return nil
}

// Convolve convolves the image with a square odd-sized kernel.
// The kernel is not normalized; libvips uses scale 1, so a blur kernel
// should already sum to 1. The kernel centre is the convolution origin.
func (r *ImageRef) Convolve(kernel [][]float64) error {
	if r == nil || r.image == nil {
		return ErrImageClosed
	}
	h := len(kernel)
	if h == 0 || h%2 == 0 {
		return fmt.Errorf("convolution kernel height must be a positive odd number")
	}
	w := len(kernel[0])
	if w == 0 || w%2 == 0 {
		return fmt.Errorf("convolution kernel width must be a positive odd number")
	}
	buf := make([]byte, w*h*8)
	for y, row := range kernel {
		if len(row) != w {
			return fmt.Errorf("convolution kernel row %d has %d values, want %d", y, len(row), w)
		}
		for x, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("convolution kernel contains a non-finite value")
			}
			binary.LittleEndian.PutUint64(buf[(y*w+x)*8:], math.Float64bits(v))
		}
	}
	mask, err := NewImageFromMemory(buf, w, h, 1, BandFormatDouble, InterpretationMatrix)
	if err != nil {
		return err
	}
	defer mask.Close()
	mask.image.Xoffset = C.int(w / 2)
	mask.image.Yoffset = C.int(h / 2)
	out, err := vipsGenConv(r.image, mask.image, nil)
	runtime.KeepAlive(buf)
	if err != nil {
		return err
	}
	r.setImage(out)
	return nil
}

// Threshold maps each band to 0 or 255. Samples greater than or equal to
// value become 255. The comparison constant is repeated for every band,
// including alpha when the image has one.
func (r *ImageRef) Threshold(value float64) error {
	if r == nil || r.image == nil {
		return ErrImageClosed
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("threshold must be finite")
	}
	bands := r.Bands()
	if bands < 1 {
		return fmt.Errorf("image has no bands")
	}
	consts := make([]float64, bands)
	for i := range consts {
		consts[i] = value
	}
	out, err := vipsGenRelationalConst(r.image, OperationRelationalMoreeq, consts)
	if err != nil {
		return err
	}
	r.setImage(out)
	return nil
}
