package utils

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCopyBodyToLogWithMasking(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
		contains    []string
		notContains []string
	}{
		{
			name:        "JSON request with password",
			contentType: "application/json",
			body:        `{"username":"john","password":"secret123","email":"john@test.com"}`,
			contains:    []string{`"username":"john"`, `"password":"****MASKED****"`, `"email":"john@test.com"`},
			notContains: []string{"secret123"},
		},
		{
			name:        "Form request with token",
			contentType: "application/x-www-form-urlencoded",
			body:        "username=john&token=abc123xyz&email=john@test.com",
			contains:    []string{"username=john", "token=abc1"},
			notContains: []string{"abc123xyz"},
		},
		{
			name:        "Empty body",
			contentType: "application/json",
			body:        "",
			contains:    []string{},
			notContains: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodPost, "/test", io.NopCloser(bytes.NewBufferString(tt.body)))
			req.Header.Set("Content-Type", tt.contentType)

			// Call function
			bodyCopy, bodyOriginal, err := CopyBodyToLogWithMasking(req.Body, req.Header.Get("Content-Type"))
			if err != nil {
				t.Fatalf("CopyBodyToLogWithMasking() error = %v", err)
			}

			// Verify original body is restored
			originalBytes, err := io.ReadAll(bodyOriginal)
			if err != nil {
				t.Fatalf("Failed to read original body: %v", err)
			}
			if string(originalBytes) != tt.body {
				t.Errorf("Original body not preserved: got %q, want %q", string(originalBytes), tt.body)
			}

			// Verify masked body
			maskedStr := bodyCopy.String()
			for _, substr := range tt.contains {
				if !strings.Contains(maskedStr, substr) {
					t.Errorf("Masked body should contain %q, got: %s", substr, maskedStr)
				}
			}

			for _, substr := range tt.notContains {
				if strings.Contains(maskedStr, substr) {
					t.Errorf("Masked body should NOT contain %q, got: %s", substr, maskedStr)
				}
			}
		})
	}
}

func TestCopyBodyToLog(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "Simple body",
			body: `{"username":"john","password":"secret123"}`,
		},
		{
			name: "Empty body",
			body: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create body
			body := io.NopCloser(bytes.NewBufferString(tt.body))

			// Call function
			bodyCopy, bodyOriginal, err := CopyBodyToLog(body)
			if err != nil {
				t.Fatalf("CopyBodyToLog() error = %v", err)
			}

			// Verify original body is restored
			originalBytes, err := io.ReadAll(bodyOriginal)
			if err != nil {
				t.Fatalf("Failed to read original body: %v", err)
			}
			if string(originalBytes) != tt.body {
				t.Errorf("Original body not preserved: got %q, want %q", string(originalBytes), tt.body)
			}

			// Verify body copy matches original (no masking)
			if bodyCopy.String() != tt.body {
				t.Errorf("Body copy doesn't match: got %q, want %q", bodyCopy.String(), tt.body)
			}
		})
	}
}
