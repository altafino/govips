package imghttp

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/altafino/govips/v2/img"
)

// Request is an HTTP image upload bound to an img pipeline.
// Chain methods match img.Pipeline and return Request.
type Request struct {
	pipe  img.Pipeline
	r     *http.Request
	cache string
	auto  bool
	etag  bool
}

// FromRequest starts a pipeline for r. The body is read in Respond.
// The default limits are img.ServerLimits. The default cache policy is
// "public, max-age=3600". ETags are enabled.
func FromRequest(r *http.Request) Request {
	pipe := img.NewPipeline().Limits(img.ServerLimits())
	if r != nil {
		pipe = pipe.WithContext(r.Context())
	} else {
		pipe = pipe.WithContext(nil)
		st := Request{pipe: pipe, etag: true, cache: "public, max-age=3600"}
		return st
	}
	return Request{pipe: pipe, r: r, cache: "public, max-age=3600", etag: true}
}

// CacheControl sets the Cache-Control header. An empty value omits it.
func (q Request) CacheControl(v string) Request {
	q.cache = v
	return q
}

// DisableETag turns off ETag and If-None-Match handling.
func (q Request) DisableETag() Request {
	q.etag = false
	return q
}

// Respond reads the body, encodes the pipeline, and writes the response.
// A matching If-None-Match returns 304 without encoding. The ETag covers
// the pipeline plan and the request bytes.
func (q Request) Respond(w http.ResponseWriter) error {
	if q.r == nil {
		http.Error(w, "missing request", http.StatusBadRequest)
		return img.ErrInvalidInput
	}
	limit := q.pipe.EffectiveLimits().MaxInputBytes
	body, err := readBody(q.r.Body, limit)
	if err != nil {
		status := http.StatusBadRequest
		if err == img.ErrImageTooLarge {
			status = http.StatusRequestEntityTooLarge
		}
		http.Error(w, err.Error(), status)
		return err
	}
	im := q.pipe.FromBytes(body)
	if q.auto {
		if f, ok := Negotiate(q.r.Header.Get("Accept")); ok {
			im = im.UseFormat(f)
		}
	}
	if q.etag {
		plan, planErr := im.Explain()
		if planErr != nil {
			http.Error(w, planErr.Error(), http.StatusBadRequest)
			return planErr
		}
		sum := sha256.Sum256([]byte(plan.String() + "\n" + hex.EncodeToString(bodyHash(body))))
		tag := `"` + hex.EncodeToString(sum[:16]) + `"`
		w.Header().Set("ETag", tag)
		if etagMatch(q.r.Header.Get("If-None-Match"), tag) {
			w.WriteHeader(http.StatusNotModified)
			return nil
		}
	}
	buf, stats, err := im.BytesWithStats()
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return err
	}
	if q.cache != "" {
		w.Header().Set("Cache-Control", q.cache)
	}
	mime := stats.OutputFormat.MIME()
	if mime == "" || mime == "application/octet-stream" {
		mime = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Length", strconv.Itoa(len(buf)))
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(buf)
	return err
}

func readBody(r io.Reader, max int64) ([]byte, error) {
	if r == nil {
		return nil, img.ErrInvalidInput
	}
	if max <= 0 {
		max = img.DefaultLimits().MaxInputBytes
	}
	lr := &io.LimitedReader{R: r, N: max + 1}
	buf, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(buf)) > max {
		return nil, img.ErrImageTooLarge
	}
	return buf, nil
}

func bodyHash(b []byte) []byte {
	sum := sha256.Sum256(b)
	return sum[:]
}

func etagMatch(header, tag string) bool {
	if header == "" {
		return false
	}
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		part = strings.TrimPrefix(part, "W/")
		if part == tag || part == "*" {
			return true
		}
	}
	return false
}

func statusFor(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case is(err, img.ErrImageTooLarge), is(err, img.ErrOutputTooLarge):
		return http.StatusRequestEntityTooLarge
	case is(err, img.ErrUnsupportedFormat), is(err, img.ErrCodecUnavailable), is(err, img.ErrUnsupportedOperation):
		return http.StatusUnsupportedMediaType
	case is(err, img.ErrResourceLimit):
		return http.StatusServiceUnavailable
	case is(err, img.ErrInvalidInput), is(err, img.ErrInvalidDimensions), is(err, img.ErrInvalidPipeline):
		return http.StatusBadRequest
	default:
		return http.StatusUnprocessableEntity
	}
}

func is(err, target error) bool {
	return errors.Is(err, target)
}
