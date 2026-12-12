package vips

// #include <vips/vips.h>
import "C"

import (
	"errors"
	"fmt"
	dbg "runtime/debug"
	"unsafe"
)

var (
	// ErrUnsupportedImageFormat when image type is unsupported
	ErrUnsupportedImageFormat = errors.New("unsupported image format")

	// ErrImageClosed is returned when an operation is used on an ImageRef
	// that has already been closed. Use-after-close is not safe: the native
	// image has been unreferenced.
	ErrImageClosed = errors.New("govips: image is closed")
)

func handleImageError(out *C.VipsImage) error {
	if out != nil {
		clearImage(out)
	}

	return handleVipsError()
}

func handleSaveBufferError(out unsafe.Pointer) error {
	if out != nil {
		gFreePointer(out)
	}

	return handleVipsError()
}

func handleVipsError() error {
	s := C.GoString(C.vips_error_buffer())
	C.vips_error_clear()

	return fmt.Errorf("%v\nStack:\n%s", s, dbg.Stack())
}
