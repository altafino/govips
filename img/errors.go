package img

import "errors"

// Sentinel errors. Terminal calls wrap them with fmt.Errorf and %w so
// errors.Is and errors.As work. The text after the sentinel names the
// operation and does not include pixel data.
var (
	// ErrInvalidInput means a constructor or option was rejected before decode.
	ErrInvalidInput = errors.New("img: invalid input")
	// ErrInvalidDimensions means a size, crop, or scale is not usable.
	ErrInvalidDimensions = errors.New("img: invalid dimensions")
	// ErrUnsupportedFormat means the bytes are not an image img can route.
	ErrUnsupportedFormat = errors.New("img: unsupported format")
	// ErrUnsupportedOperation means the operation cannot be applied to this image.
	ErrUnsupportedOperation = errors.New("img: unsupported operation")
	// ErrCodecUnavailable means this libvips build cannot read or write the format.
	ErrCodecUnavailable = errors.New("img: codec unavailable")
	// ErrDecodeFailed means libvips rejected the input.
	ErrDecodeFailed = errors.New("img: decode failed")
	// ErrEncodeFailed means libvips rejected the output.
	ErrEncodeFailed = errors.New("img: encode failed")
	// ErrImageTooLarge means the input exceeded a configured pixel or byte limit.
	ErrImageTooLarge = errors.New("img: image too large")
	// ErrOutputTooLarge means the encoded output exceeded MaxOutputBytes.
	ErrOutputTooLarge = errors.New("img: output too large")
	// ErrResourceLimit means a frame, page, timeout, or concurrency limit was hit.
	ErrResourceLimit = errors.New("img: resource limit")
	// ErrInvalidPipeline means the chain itself is inconsistent.
	ErrInvalidPipeline = errors.New("img: invalid pipeline")
	// ErrTargetSizeUnreachable means MaxFileSize could not be met in the allowed attempts.
	ErrTargetSizeUnreachable = errors.New("img: target size unreachable")
)

// Error is a terminal failure with the operation name attached.
// Unwrap returns the sentinel when one was recorded.
type Error struct {
	Op  string
	Err error
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e == nil {
		return "img: error"
	}
	if e.Op == "" {
		if e.Err != nil {
			return e.Err.Error()
		}
		return "img: error"
	}
	if e.Err != nil {
		return "img: " + e.Op + ": " + e.Err.Error()
	}
	return "img: " + e.Op
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

func wrap(op string, sentinel, err error) error {
	if err == nil && sentinel == nil {
		return nil
	}
	if sentinel == nil {
		return &Error{Op: op, Err: err}
	}
	if err == nil {
		return &Error{Op: op, Err: sentinel}
	}
	return &Error{Op: op, Err: join(sentinel, err)}
}

func join(sentinel, err error) error {
	return &joined{a: sentinel, b: err}
}

type joined struct{ a, b error }

func (j *joined) Error() string { return j.a.Error() + ": " + j.b.Error() }

func (j *joined) Unwrap() []error { return []error{j.a, j.b} }
