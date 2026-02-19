// Package rest contains HTTP wrapper for making
// HTTP REST calls to external API
package rest

import (
	"context"
	"io"
	"net/http"
	"time"

	"templateweb/internal/pkg/log"
)

// Request wrapper Request from net/http built-in library
type Request struct {
	req *http.Request
	err error
	Opts
}

// Opts rest options
type Opts struct {
	TargetComponent string
	Proxy           string
	Timeout         time.Duration
	SkipTLS         bool

	Logger *log.Logger
}

// Params map type parameters
type Params map[string]string

// POST create post request
func POST(ctx context.Context, url string, body io.Reader, opts ...Opts) (*Request, error) {
	rc := new(Request)
	if len(opts) > 0 {
		rc.Opts = opts[0]
	}

	return rc.newRequest(ctx, http.MethodPost, url, body)
}

// GET create get request
func GET(ctx context.Context, url string, opts ...Opts) (*Request, error) {
	rc := new(Request)
	if len(opts) > 0 {
		rc.Opts = opts[0]
	}

	return rc.newRequest(ctx, http.MethodGet, url, nil)
}

// DELETE create delete request
func DELETE(ctx context.Context, url string, body io.Reader, opts ...Opts) (*Request, error) {
	rc := new(Request)
	if len(opts) > 0 {
		rc.Opts = opts[0]
	}

	return rc.newRequest(ctx, http.MethodDelete, url, body)
}

// PUT create put request
func PUT(ctx context.Context, url string, body io.Reader, opts ...Opts) (*Request, error) {
	rc := new(Request)
	if len(opts) > 0 {
		rc.Opts = opts[0]
	}

	return rc.newRequest(ctx, http.MethodPut, url, body)
}

// PATCH create patch request
func PATCH(ctx context.Context, url string, body io.Reader, opts ...Opts) (*Request, error) {
	rc := new(Request)
	if len(opts) > 0 {
		rc.Opts = opts[0]
	}

	return rc.newRequest(ctx, http.MethodPatch, url, body)
}

// Header add header
func (c *Request) Header(key, value string) *Request {
	c.req.Header.Add(key, value)
	return c
}

// newRequest wrapper of http NewRequest
func (c *Request) newRequest(ctx context.Context, method string, url string, body io.Reader) (*Request, error) {
	c.req, c.err = http.NewRequestWithContext(ctx, method, url, body)
	return c, c.err
}

// Do execute request
func (c *Request) Do() Responder {
	var err error

	if c.err != nil {
		return newResponse(nil).WithError(c.err)
	}

	httpClient := http.DefaultClient

	httpClient.Transport = newCustomTransportHook(c.Opts)

	if int(c.Timeout) > 0 {
		httpClient.Timeout = c.Timeout
	}

	// default headers
	if c.req.Header.Get("Content-Type") == "" {
		c.req.Header.Set("Content-Type", "application/json")
	}

	response, err := httpClient.Do(c.req)
	if err != nil {
		return newResponse(nil).WithError(err)
	}

	return newResponse(response)
}
