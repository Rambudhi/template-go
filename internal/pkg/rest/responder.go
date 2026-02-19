package rest

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
)

// Responder wrapper for Response from net/http built-in library
type Responder interface {
	Code() int
	Status() string
	Header() http.Header
	Size() int64
	Body() []byte

	IsInformative() bool
	IsSuccess() bool
	IsRedirected() bool
	IsClientError() bool
	IsServerError() bool

	Error() error
	WithError(error) *Response
}

func newResponse(resp *http.Response) *Response {
	r := &Response{
		httpResponse: resp,
	}
	r.extractBody()
	return r
}

// Response http response client
type Response struct {
	httpResponse *http.Response

	responseBody []byte
	err          []error
}

// Code Get http response status code
func (r *Response) Code() int {
	if r.httpResponse == nil {
		return 0
	}
	return r.httpResponse.StatusCode
}

// Status Get http response status text
func (r *Response) Status() string {
	if r.httpResponse == nil {
		return ""
	}
	return r.httpResponse.Status
}

// Header Get http response header
func (r *Response) Header() http.Header {
	if r.httpResponse == nil {
		return nil
	}
	return r.httpResponse.Header
}

// Size Get http response content length
func (r *Response) Size() int64 {
	if r.httpResponse == nil {
		return 0
	}
	return r.httpResponse.ContentLength
}

func (r *Response) extractBody() {
	if r.httpResponse != nil {
		buf := &bytes.Buffer{}
		if _, errCopy := io.Copy(buf, r.httpResponse.Body); errCopy != nil {
			r.err = append(r.err, errCopy)
		}
		r.responseBody = buf.Bytes()
		r.httpResponse.Body.Close()
	}
}

// Body Get http response body
func (r *Response) Body() []byte {
	return r.responseBody
}

// Error Get response error
func (r *Response) Error() error {
	var temp []string
	if r.err != nil {
		if len(r.err) == 1 {
			return r.err[0]
		}
		for _, v := range r.err {
			temp = append(temp, v.Error())
		}
		return errors.New(strings.Join(temp, ", "))
	}
	return nil
}

// WithError add error to response
func (r *Response) WithError(e error) *Response {
	r.err = append(r.err, e)
	return r
}

// IsInformative responses (100–199)
func (r *Response) IsInformative() bool {
	if r.httpResponse == nil {
		return false
	}
	i := r.httpResponse.StatusCode
	if (i >= 100) && (i <= 199) {
		return true
	}

	return false
}

// IsSuccess responses (200–299)
func (r *Response) IsSuccess() bool {
	if r.httpResponse == nil {
		return false
	}
	i := r.httpResponse.StatusCode
	if (i >= 200) && (i <= 299) {
		return true
	}

	return false
}

// IsRedirected (300–399)
func (r *Response) IsRedirected() bool {
	if r.httpResponse == nil {
		return false
	}
	i := r.httpResponse.StatusCode
	if (i >= 300) && (i <= 399) {
		return true
	}

	return false
}

// IsClientError (400–499)
func (r *Response) IsClientError() bool {
	if r.httpResponse == nil {
		return false
	}
	i := r.httpResponse.StatusCode
	if (i >= 400) && (i <= 499) {
		return true
	}

	return false
}

// IsServerError (500–599)
func (r *Response) IsServerError() bool {
	if r.httpResponse == nil {
		return false
	}
	i := r.httpResponse.StatusCode
	if (i >= 500) && (i <= 599) {
		return true
	}

	return false
}
