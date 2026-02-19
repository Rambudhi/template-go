package utils

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"templateweb/internal/pkg/constants"
)

// ParseMultipartFileFromRequest parses a file upload stream from a http.Request
func ParseMultipartFileFromRequest(r *http.Request) (file []byte, fileHeader *multipart.FileHeader, err error) {
	f, header, err := r.FormFile("file")
	if err != nil {
		return nil, nil, fmt.Errorf("error parsing multipart: %w", err)
	}
	defer f.Close()

	b, err := io.ReadAll(f)
	if err != nil {
		return nil, nil, fmt.Errorf("error slurping multipart: %w", err)
	}

	return b, header, nil
}

// ParseMultipartFormFromRequest parses a multipart form request from a http.Request
// Returns the parsed form values and any files in the request
func ParseMultipartFormFromRequest(r *http.Request) (*multipart.Form, error) {
	err := r.ParseMultipartForm(constants.MaxMultipartFormToParse)
	if err != nil {
		return nil, fmt.Errorf("error parsing multipart form: %w", err)
	}

	return r.MultipartForm, nil
}

// CopyBodyToLog parses request body and copies it to the output.
// The input request body would be copied & exhausted, then re-assigned
// so it can be used again.
// If the body is too large, the resulting body copy to log may be truncated.
//
// If error happens, the original body is still returned & still has to be
// re-assigned to the original *http.Request / *http.Response object.
//
// you can additionally set the max body chunk, otherwise it uses the default from
// constants.MaxBodyChunkToLog
func CopyBodyToLog(body io.ReadCloser, customChunk ...int) (bodyCopy *bytes.Buffer, bodyOriginal io.ReadCloser, err error) {
	bodyCopy = bytes.NewBuffer([]byte{})

	bodyBytes, err := io.ReadAll(body)
	body.Close()
	if err != nil {
		bodyOriginal = io.NopCloser(bytes.NewBuffer([]byte{})) // restore the body if something happens
		return nil, bodyOriginal, err
	}

	bodyOriginal = io.NopCloser(bytes.NewReader(bodyBytes))

	maxChunk := constants.MaxBodyChunkToLog
	if len(customChunk) > 0 {
		maxChunk = customChunk[0]
	}

	// copy the body & only write up to max chunk to log
	if len(bodyBytes) > maxChunk {
		bodyCopy.Write(bodyBytes[:maxChunk])
		bodyCopy.WriteString("... (truncated)")
	} else {
		bodyCopy.Write(bodyBytes)
	}

	return bodyCopy, bodyOriginal, nil
}

// CopyBodyToLogWithMasking parses request body, masks sensitive fields, and copies it to the output.
// The input request body would be copied & exhausted, then re-assigned so it can be used again.
// Sensitive fields are masked based on field name patterns.
//
// If error happens, the original body is still returned & still has to be
// re-assigned to the original *http.Request / *http.Response object.
//
// you can additionally set the max body chunk, otherwise it uses the default from
// constants.MaxBodyChunkToLog
func CopyBodyToLogWithMasking(body io.ReadCloser, contentType string, customChunk ...int) (bodyCopy *bytes.Buffer, bodyOriginal io.ReadCloser, err error) {
	bodyCopy = bytes.NewBuffer([]byte{})

	bodyBytes, err := io.ReadAll(body)
	body.Close()
	if err != nil {
		bodyOriginal = io.NopCloser(bytes.NewBuffer([]byte{})) // restore the body if something happens
		return nil, bodyOriginal, err
	}

	bodyOriginal = io.NopCloser(bytes.NewReader(bodyBytes))

	// Mask sensitive fields before logging
	maskedBytes := MaskHTTPBodyBytes(contentType, bodyBytes)

	maxChunk := constants.MaxBodyChunkToLog
	if len(customChunk) > 0 {
		maxChunk = customChunk[0]
	}

	// copy the masked body & only write up to max chunk to log
	if len(maskedBytes) > maxChunk {
		bodyCopy.Write(maskedBytes[:maxChunk])
		bodyCopy.WriteString("... (truncated)")
	} else {
		bodyCopy.Write(maskedBytes)
	}

	return bodyCopy, bodyOriginal, nil
}

// CopyResponseBodyToLogWithMasking works the same as the request counterpart
func CopyResponseBodyToLogWithMasking(body io.ReadCloser, resp *http.Response, customChunk ...int) (bodyCopy *bytes.Buffer, bodyOriginal io.ReadCloser, err error) {
	bodyCopy = bytes.NewBuffer([]byte{})

	bodyBytes, err := io.ReadAll(body)
	body.Close()
	if err != nil {
		bodyOriginal = io.NopCloser(bytes.NewBuffer([]byte{})) // restore the body if something happens
		return nil, bodyOriginal, err
	}

	bodyOriginal = io.NopCloser(bytes.NewReader(bodyBytes))

	// Mask sensitive fields before logging
	maskedBytes := MaskHTTPBodyBytes(resp.Header.Get("Content-Type"), bodyBytes)

	maxChunk := constants.MaxBodyChunkToLog
	if len(customChunk) > 0 {
		maxChunk = customChunk[0]
	}

	// copy the masked body & only write up to max chunk to log
	if len(maskedBytes) > maxChunk {
		bodyCopy.Write(maskedBytes[:maxChunk])
		bodyCopy.WriteString("... (truncated)")
	} else {
		bodyCopy.Write(maskedBytes)
	}

	return bodyCopy, bodyOriginal, nil
}
