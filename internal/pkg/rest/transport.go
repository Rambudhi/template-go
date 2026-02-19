package rest

import (
	"bytes"
	"crypto/tls"
	"net/http"
	"net/url"
	"time"

	"templateweb/internal/pkg/log"
	"templateweb/internal/pkg/utils"
)

// customTransportHook custom transport to use a logger, implement http.RoundTripper
type customTransportHook struct {
	TargetComponent string
	Transport       http.RoundTripper
	Log             *log.Logger
}

// newCustomTransportHook wrap transport for logging
func newCustomTransportHook(opt Opts) http.RoundTripper {
	tr := http.DefaultTransport

	if opt.SkipTLS || opt.Proxy != "" {
		ctr := &http.Transport{}
		if opt.SkipTLS {
			ctr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
		}

		if opt.Proxy != "" {
			proxyURL, err := url.Parse(opt.Proxy)
			if err != nil {
				panic(err)
			}
			ctr.Proxy = http.ProxyURL(proxyURL)
		}
		tr = ctr
	}

	return &customTransportHook{
		Transport:       tr,
		Log:             opt.Logger,
		TargetComponent: opt.TargetComponent,
	}
}

// RoundTrip custom roundtrip implements http.RoundTripper
func (t *customTransportHook) RoundTrip(req *http.Request) (*http.Response, error) {
	transport := http.DefaultTransport
	if t.Transport != nil {
		transport = t.Transport
	}

	reqBody, _ := hookRequest(req)
	httpHeader := utils.MaskHTTPHeaders(req.Header.Clone())

	start := time.Now()
	resp, err := transport.RoundTrip(req)
	latency := time.Since(start)
	if err != nil {
		return resp, err
	}

	resBody, _ := hookResponse(resp)

	if t.Log != nil {
		t.Log.HTTPLogTraffic(req.Context(), t.TargetComponent, req.Method, req.URL.String(), httpHeader, reqBody.Bytes(), resBody.Bytes(), resp.StatusCode, latency)
	}

	return resp, err
}

func hookRequest(req *http.Request) (*bytes.Buffer, error) {
	if req.Body != nil {
		bodyCopy, bodyOriginal, err := utils.CopyBodyToLogWithMasking(req.Body, req.Header.Get("Content-Type"))
		req.Body = bodyOriginal
		return bodyCopy, err
	}
	return bytes.NewBuffer([]byte{}), nil
}

func hookResponse(resp *http.Response) (*bytes.Buffer, error) {
	if resp.Body != nil {
		bodyCopy, bodyOriginal, err := utils.CopyResponseBodyToLogWithMasking(resp.Body, resp)
		resp.Body = bodyOriginal
		return bodyCopy, err
	}
	return bytes.NewBuffer([]byte{}), nil
}
