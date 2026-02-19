package rest

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"templateweb/internal/pkg/log"
	"templateweb/internal/pkg/utils"
)

func TestPOST(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	testLogger := log.GlobalLogger()

	tests := []struct {
		name           string
		serverHandler  http.HandlerFunc
		requestBody    string
		opts           Opts
		expectedStatus int
		expectedBody   string
		shouldError    bool
	}{
		{
			name: "successful POST request",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					t.Errorf("expected POST method, got %s", r.Method)
				}
				body, _ := io.ReadAll(r.Body)
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`{"message":"created","received":"` + string(body) + `"}`))
			},
			requestBody: `{"name":"test"}`,
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          testLogger,
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   `{"message":"created","received":"{"name":"test"}"}`,
			shouldError:    false,
		},
		{
			name: "POST with custom headers",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Custom-Header") != "custom-value" {
					t.Errorf("expected X-Custom-Header to be 'custom-value', got '%s'", r.Header.Get("X-Custom-Header"))
				}
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"status":"ok"}`))
			},
			requestBody: `{"data":"test"}`,
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          testLogger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"ok"}`,
			shouldError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.serverHandler)
			defer server.Close()

			req, err := POST(ctx, server.URL, bytes.NewBufferString(tt.requestBody), tt.opts)
			if err != nil {
				t.Fatalf("failed to create POST request: %v", err)
			}

			if tt.name == "POST with custom headers" {
				req.Header("X-Custom-Header", "custom-value")
			}

			resp := req.Do()

			if tt.shouldError && resp.Error() == nil {
				t.Error("expected error but got none")
			}

			if !tt.shouldError && resp.Error() != nil {
				t.Errorf("unexpected error: %v", resp.Error())
			}

			if !tt.shouldError {
				if resp.Code() != tt.expectedStatus {
					t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.Code())
				}

				if string(resp.Body()) != tt.expectedBody {
					t.Errorf("expected body %s, got %s", tt.expectedBody, string(resp.Body()))
				}
			}
		})
	}
}

func TestGET(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	tests := []struct {
		name           string
		serverHandler  http.HandlerFunc
		opts           Opts
		expectedStatus int
		expectedBody   string
		shouldError    bool
	}{
		{
			name: "successful GET request",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("expected GET method, got %s", r.Method)
				}
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"data":"test data"}`))
			},
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"data":"test data"}`,
			shouldError:    false,
		},
		{
			name: "GET with query parameters",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("key") != "value" {
					t.Errorf("expected query param key=value, got key=%s", r.URL.Query().Get("key"))
				}
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"query":"received"}`))
			},
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"query":"received"}`,
			shouldError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.serverHandler)
			defer server.Close()

			url := server.URL
			if tt.name == "GET with query parameters" {
				url += "?key=value"
			}

			req, err := GET(ctx, url, tt.opts)
			if err != nil {
				t.Fatalf("failed to create GET request: %v", err)
			}

			resp := req.Do()

			if tt.shouldError && resp.Error() == nil {
				t.Error("expected error but got none")
			}

			if !tt.shouldError && resp.Error() != nil {
				t.Errorf("unexpected error: %v", resp.Error())
			}

			if !tt.shouldError {
				if resp.Code() != tt.expectedStatus {
					t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.Code())
				}

				if string(resp.Body()) != tt.expectedBody {
					t.Errorf("expected body %s, got %s", tt.expectedBody, string(resp.Body()))
				}
			}
		})
	}
}

func TestDELETE(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	tests := []struct {
		name           string
		serverHandler  http.HandlerFunc
		requestBody    string
		opts           Opts
		expectedStatus int
		expectedBody   string
		shouldError    bool
	}{
		{
			name: "successful DELETE request",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodDelete {
					t.Errorf("expected DELETE method, got %s", r.Method)
				}
				w.WriteHeader(http.StatusNoContent)
			},
			requestBody: "",
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusNoContent,
			expectedBody:   "",
			shouldError:    false,
		},
		{
			name: "DELETE with body",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodDelete {
					t.Errorf("expected DELETE method, got %s", r.Method)
				}
				body, _ := io.ReadAll(r.Body)
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"deleted":"` + string(body) + `"}`))
			},
			requestBody: `{"id":"123"}`,
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"deleted":"{"id":"123"}"}`,
			shouldError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.serverHandler)
			defer server.Close()

			var body io.Reader
			if tt.requestBody != "" {
				body = bytes.NewBufferString(tt.requestBody)
			}

			req, err := DELETE(ctx, server.URL, body, tt.opts)
			if err != nil {
				t.Fatalf("failed to create DELETE request: %v", err)
			}

			resp := req.Do()

			if tt.shouldError && resp.Error() == nil {
				t.Error("expected error but got none")
			}

			if !tt.shouldError && resp.Error() != nil {
				t.Errorf("unexpected error: %v", resp.Error())
			}

			if !tt.shouldError {
				if resp.Code() != tt.expectedStatus {
					t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.Code())
				}

				if string(resp.Body()) != tt.expectedBody {
					t.Errorf("expected body %s, got %s", tt.expectedBody, string(resp.Body()))
				}
			}
		})
	}
}

func TestPUT(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	tests := []struct {
		name           string
		serverHandler  http.HandlerFunc
		requestBody    string
		opts           Opts
		expectedStatus int
		expectedBody   string
		shouldError    bool
	}{
		{
			name: "successful PUT request",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut {
					t.Errorf("expected PUT method, got %s", r.Method)
				}
				body, _ := io.ReadAll(r.Body)
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"updated":"` + string(body) + `"}`))
			},
			requestBody: `{"name":"updated"}`,
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"updated":"{"name":"updated"}"}`,
			shouldError:    false,
		},
		{
			name: "PUT with empty body",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut {
					t.Errorf("expected PUT method, got %s", r.Method)
				}
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"status":"ok"}`))
			},
			requestBody: "",
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"ok"}`,
			shouldError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.serverHandler)
			defer server.Close()

			var body io.Reader
			if tt.requestBody != "" {
				body = bytes.NewBufferString(tt.requestBody)
			}

			req, err := PUT(ctx, server.URL, body, tt.opts)
			if err != nil {
				t.Fatalf("failed to create PUT request: %v", err)
			}

			resp := req.Do()

			if tt.shouldError && resp.Error() == nil {
				t.Error("expected error but got none")
			}

			if !tt.shouldError && resp.Error() != nil {
				t.Errorf("unexpected error: %v", resp.Error())
			}

			if !tt.shouldError {
				if resp.Code() != tt.expectedStatus {
					t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.Code())
				}

				if string(resp.Body()) != tt.expectedBody {
					t.Errorf("expected body %s, got %s", tt.expectedBody, string(resp.Body()))
				}
			}
		})
	}
}

func TestPATCH(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	tests := []struct {
		name           string
		serverHandler  http.HandlerFunc
		requestBody    string
		opts           Opts
		expectedStatus int
		expectedBody   string
		shouldError    bool
	}{
		{
			name: "successful PATCH request",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPatch {
					t.Errorf("expected PATCH method, got %s", r.Method)
				}
				body, _ := io.ReadAll(r.Body)
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"patched":"` + string(body) + `"}`))
			},
			requestBody: `{"field":"value"}`,
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"patched":"{"field":"value"}"}`,
			shouldError:    false,
		},
		{
			name: "PATCH partial update",
			serverHandler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPatch {
					t.Errorf("expected PATCH method, got %s", r.Method)
				}
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"status":"partially updated"}`))
			},
			requestBody: `{"name":"new name"}`,
			opts: Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"partially updated"}`,
			shouldError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.serverHandler)
			defer server.Close()

			var body io.Reader
			if tt.requestBody != "" {
				body = bytes.NewBufferString(tt.requestBody)
			}

			req, err := PATCH(ctx, server.URL, body, tt.opts)
			if err != nil {
				t.Fatalf("failed to create PATCH request: %v", err)
			}

			resp := req.Do()

			if tt.shouldError && resp.Error() == nil {
				t.Error("expected error but got none")
			}

			if !tt.shouldError && resp.Error() != nil {
				t.Errorf("unexpected error: %v", resp.Error())
			}

			if !tt.shouldError {
				if resp.Code() != tt.expectedStatus {
					t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.Code())
				}

				if string(resp.Body()) != tt.expectedBody {
					t.Errorf("expected body %s, got %s", tt.expectedBody, string(resp.Body()))
				}
			}
		})
	}
}

func TestRequestTimeout(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req, err := GET(ctx, server.URL, Opts{
		TargetComponent: "TEST_API",
		Timeout:         100 * time.Millisecond,
		Logger:          logger,
	})
	if err != nil {
		t.Fatalf("failed to create GET request: %v", err)
	}

	resp := req.Do()

	if resp.Error() == nil {
		t.Error("expected timeout error but got none")
	}

	if resp.Error() != nil && !strings.Contains(resp.Error().Error(), "context deadline exceeded") &&
		!strings.Contains(resp.Error().Error(), "Client.Timeout") {
		t.Errorf("expected timeout error, got: %v", resp.Error())
	}
}

func TestResponseStatusChecks(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	tests := []struct {
		name           string
		statusCode     int
		checkFunc      string
		expectedResult bool
	}{
		{"Success 200", http.StatusOK, "IsSuccess", true},
		{"Success 201", http.StatusCreated, "IsSuccess", true},
		{"Redirect 301", http.StatusMovedPermanently, "IsRedirected", true},
		{"Client Error 404", http.StatusNotFound, "IsClientError", true},
		{"Server Error 500", http.StatusInternalServerError, "IsServerError", true},
		{"Not Success 404", http.StatusNotFound, "IsSuccess", false},
		{"Not Client Error 200", http.StatusOK, "IsClientError", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			req, err := GET(ctx, server.URL, Opts{
				TargetComponent: "TEST_API",
				Logger:          logger,
			})
			if err != nil {
				t.Fatalf("failed to create GET request: %v", err)
			}

			resp := req.Do()

			var result bool
			switch tt.checkFunc {
			case "IsInformative":
				result = resp.IsInformative()
			case "IsSuccess":
				result = resp.IsSuccess()
			case "IsRedirected":
				result = resp.IsRedirected()
			case "IsClientError":
				result = resp.IsClientError()
			case "IsServerError":
				result = resp.IsServerError()
			}

			if result != tt.expectedResult {
				t.Errorf("%s expected %v, got %v", tt.checkFunc, tt.expectedResult, result)
			}
		})
	}
}

func TestDefaultContentTypeHeader(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" {
			t.Errorf("expected Content-Type to be application/json, got %s", contentType)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req, err := POST(ctx, server.URL, bytes.NewBufferString(`{}`), Opts{
		TargetComponent: "TEST_API",
		Logger:          logger,
	})
	if err != nil {
		t.Fatalf("failed to create POST request: %v", err)
	}

	req.Do()
}

func TestCustomContentTypeHeader(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType := r.Header.Get("Content-Type")
		if contentType != "text/plain" {
			t.Errorf("expected Content-Type to be text/plain, got %s", contentType)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req, err := POST(ctx, server.URL, bytes.NewBufferString("plain text"), Opts{
		TargetComponent: "TEST_API",
		Logger:          logger,
	})
	if err != nil {
		t.Fatalf("failed to create POST request: %v", err)
	}

	req.Header("Content-Type", "text/plain")
	req.Do()
}

func TestWithoutLogger(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	req, err := GET(ctx, server.URL, Opts{
		TargetComponent: "TEST_API",
		Logger:          nil,
	})
	if err != nil {
		t.Fatalf("failed to create GET request: %v", err)
	}

	resp := req.Do()

	if resp.Error() != nil {
		t.Errorf("unexpected error: %v", resp.Error())
	}

	if resp.Code() != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.Code())
	}
}

func TestWithoutOpts(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	req, err := GET(ctx, server.URL)
	if err != nil {
		t.Fatalf("failed to create GET request: %v", err)
	}

	resp := req.Do()

	if resp.Error() != nil {
		t.Errorf("unexpected error: %v", resp.Error())
	}

	if resp.Code() != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.Code())
	}
}

func TestHeaderChaining(t *testing.T) {
	utils.InitTestLogger()
	ctx := utils.CreateTestContext(t)
	logger := log.GlobalLogger()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Header-1") != "value1" {
			t.Errorf("expected X-Header-1 to be value1, got %s", r.Header.Get("X-Header-1"))
		}
		if r.Header.Get("X-Header-2") != "value2" {
			t.Errorf("expected X-Header-2 to be value2, got %s", r.Header.Get("X-Header-2"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req, err := GET(ctx, server.URL, Opts{
		TargetComponent: "TEST_API",
		Logger:          logger,
	})
	if err != nil {
		t.Fatalf("failed to create GET request: %v", err)
	}

	req.Header("X-Header-1", "value1").Header("X-Header-2", "value2")
	req.Do()
}
