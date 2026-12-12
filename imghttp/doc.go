// Package imghttp adapts img pipelines to net/http.
//
// The img package does not import net/http. Handlers built here buffer the
// request body up to the pipeline's MaxInputBytes so the limit and the ETag
// can be known before encode. Context cancellation comes from the request.
package imghttp
