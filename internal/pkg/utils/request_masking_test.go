package utils

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestGetMaskingStrategy(t *testing.T) {
	tests := []struct {
		name              string
		fieldName         string
		expectedStrategy  MaskingStrategy
		expectedSensitive bool
	}{
		{"password field - MaskAll", "password", MaskStrategyAll, true},
		{"Password with capital - MaskAll", "Password", MaskStrategyAll, true},
		{"user_password - MaskAll", "user_password", MaskStrategyAll, true},
		{"token field - MaskEnd (keep first 4)", "access_token", MaskStrategyKeepFirst4, true},
		{"api_key field - MaskEnd (keep first 4)", "api_key", MaskStrategyKeepFirst4, true},
		{"credit_card - MaskBeginning (keep last 4)", "credit_card_number", MaskStrategyKeepLast4, true},
		{"card_number - MaskBeginning (keep last 4)", "card_number", MaskStrategyKeepLast4, true},
		{"secret - MaskAll", "client_secret", MaskStrategyAll, true},
		{"pin - MaskAll", "user_pin", MaskStrategyAll, true},
		{"normal field", "username", MaskStrategyAll, false},
		{"email field", "email", MaskStrategyAll, false},
		{"name field", "full_name", MaskStrategyAll, false},
		{"id field", "user_id", MaskStrategyAll, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategy, _, isSensitive := GetMaskingStrategy(tt.fieldName)
			if isSensitive != tt.expectedSensitive {
				t.Errorf("GetMaskingStrategy(%q) sensitive = %v, want %v", tt.fieldName, isSensitive, tt.expectedSensitive)
			}
			if isSensitive && strategy != tt.expectedStrategy {
				t.Errorf("GetMaskingStrategy(%q) strategy = %v, want %v", tt.fieldName, strategy, tt.expectedStrategy)
			}
		})
	}
}

func TestIsSensitiveField(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		expected  bool
	}{
		{"password field", "password", true},
		{"Password with capital", "Password", true},
		{"user_password", "user_password", true},
		{"token field", "access_token", true},
		{"api_key field", "api_key", true},
		{"credit_card field", "credit_card_number", true},
		{"normal field", "username", false},
		{"email field", "email", false},
		{"name field", "full_name", false},
		{"id field", "user_id", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsSensitiveField(tt.fieldName)
			if result != tt.expected {
				t.Errorf("IsSensitiveField(%q) = %v, want %v", tt.fieldName, result, tt.expected)
			}
		})
	}
}

func TestApplyMaskingStrategy(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		strategy MaskingStrategy
		keepN    int
		expected string
	}{
		{
			name:     "MaskAll with string",
			value:    "secret123",
			strategy: MaskStrategyAll,
			keepN:    0,
			expected: "****MASKED****",
		},
		{
			name:     "MaskStrategyKeepLast4 with card number",
			value:    "1234567890123456",
			strategy: MaskStrategyKeepLast4,
			keepN:    0,
			expected: "************3456",
		},
		{
			name:     "MaskStrategyKeepFirst4 with token",
			value:    "abc123xyz",
			strategy: MaskStrategyKeepFirst4,
			keepN:    0,
			expected: "abc1****",
		},
		{
			name:     "MaskAll with non-string (number)",
			value:    12345,
			strategy: MaskStrategyAll,
			keepN:    0,
			expected: "****MASKED****",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := applyMaskingStrategy(tt.value, tt.strategy, tt.keepN)
			if result != tt.expected {
				t.Errorf("applyMaskingStrategy(%v, %v, %d) = %q, want %q", tt.value, tt.strategy, tt.keepN, result, tt.expected)
			}
		})
	}
}

func TestMaskJSONBody(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		contains    []string
		notContains []string
	}{
		{
			name:        "simple password masking",
			input:       `{"username":"john","password":"secret123"}`,
			contains:    []string{`"username":"john"`, `"password":"****MASKED****"`}, // MaskAll for password
			notContains: []string{"secret123"},
		},
		{
			name:        "nested object masking",
			input:       `{"user":{"name":"john","password":"secret123"},"email":"john@example.com"}`,
			contains:    []string{`"name":"john"`, `"password":"****MASKED****"`, `"email":"john@example.com"`},
			notContains: []string{"secret123"},
		},
		{
			name:        "array with tokens - keep first 4",
			input:       `{"users":[{"name":"john","token":"abc123xyz"},{"name":"jane","token":"xyz789def"}]}`,
			contains:    []string{`"name":"john"`, `"name":"jane"`, `"token":"abc1****"`}, // MaskEnd keeps first 4
			notContains: []string{"abc123xyz", "xyz789def"},
		},
		{
			name:        "multiple sensitive fields with different strategies",
			input:       `{"username":"john","password":"pass123","api_key":"key456789","email":"john@test.com"}`,
			contains:    []string{`"username":"john"`, `"password":"****MASKED****"`, `"api_key":"key4****"`, `"email":"john@test.com"`},
			notContains: []string{"pass123", "key456789"},
		},
		{
			name:        "credit card masking - keep last 4",
			input:       `{"name":"john","card_number":"1234567890123456"}`,
			contains:    []string{`"name":"john"`, `"card_number":"************3456"`}, // MaskBeginning keeps last 4
			notContains: []string{"1234567890123456"},
		},
		{
			name:        "no sensitive fields",
			input:       `{"name":"john","age":30,"city":"NYC"}`,
			contains:    []string{`"name":"john"`, `"age":30`, `"city":"NYC"`},
			notContains: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MaskJSONBytes([]byte(tt.input))
			if err != nil {
				t.Fatalf("maskJSONBody() error = %v", err)
			}
			t.Log("original:", tt.input)
			t.Log("result:", result)

			for _, substr := range tt.contains {
				if !strings.Contains(result, substr) {
					t.Errorf("maskJSONBody() result should contain %q, got: %s", substr, result)
				}
			}

			for _, substr := range tt.notContains {
				if strings.Contains(result, substr) {
					t.Errorf("maskJSONBody() result should NOT contain %q, got: %s", substr, result)
				}
			}
		})
	}
}

func TestMaskFormBody(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		contains    []string
		notContains []string
	}{
		{
			name:        "simple password masking - MaskAll",
			input:       "username=john&password=secret123",
			contains:    []string{"username=john", "password=%2A%2A%2A%2AMASKED%2A%2A%2A%2A"},
			notContains: []string{"secret123"},
		},
		{
			name:        "token with MaskEnd - keep first 4",
			input:       "email=john@test.com&token=abc123xyz&name=john",
			contains:    []string{"name=john", "token=abc1"}, // MaskEnd keeps first 4
			notContains: []string{"abc123xyz"},
		},
		{
			name:        "credit card with MaskBeginning - keep last 4",
			input:       "name=john&card_number=1234567890123456",
			contains:    []string{"name=john", "card_number="}, // Will have masked beginning
			notContains: []string{"1234567890123456"},
		},
		{
			name:        "no sensitive fields",
			input:       "name=john&city=NYC&age=30",
			contains:    []string{"name=john", "city=NYC", "age=30"},
			notContains: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := maskFormBody([]byte(tt.input))
			if err != nil {
				t.Fatalf("maskFormBody() error = %v", err)
			}

			for _, substr := range tt.contains {
				if !strings.Contains(result, substr) {
					t.Errorf("maskFormBody() result should contain %q, got: %s", substr, result)
				}
			}

			for _, substr := range tt.notContains {
				if strings.Contains(result, substr) {
					t.Errorf("maskFormBody() result should NOT contain %q, got: %s", substr, result)
				}
			}
		})
	}
}

func TestMaskValue(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected any
	}{
		{
			name:     "simple string",
			input:    "hello",
			expected: "hello",
		},
		{
			name:     "number",
			input:    42,
			expected: 42,
		},
		{
			name:     "boolean",
			input:    true,
			expected: true,
		},
		{
			name: "map with password - MaskAll",
			input: map[string]any{
				"username": "john",
				"password": "secret",
			},
			expected: map[string]any{
				"username": "john",
				"password": "****MASKED****",
			},
		},
		{
			name: "nested map with password - MaskAll",
			input: map[string]any{
				"user": map[string]any{
					"name":     "john",
					"password": "secret",
				},
			},
			expected: map[string]any{
				"user": map[string]any{
					"name":     "john",
					"password": "****MASKED****",
				},
			},
		},
		{
			name: "array with tokens - MaskEnd keeps first 4",
			input: []any{
				map[string]any{
					"name":  "john",
					"token": "abc123xyz",
				},
				map[string]any{
					"name":  "jane",
					"token": "xyz789def",
				},
			},
			expected: []any{
				map[string]any{
					"name":  "john",
					"token": "abc1****",
				},
				map[string]any{
					"name":  "jane",
					"token": "xyz7****",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskValue(tt.input)

			// Deep comparison would require reflection or JSON marshaling
			// For this test, we'll use JSON marshaling to compare
			resultJSON, _ := jsonMarshal(result)
			expectedJSON, _ := jsonMarshal(tt.expected)

			if resultJSON != expectedJSON {
				t.Errorf("maskValue() = %v, want %v", resultJSON, expectedJSON)
			}
		})
	}
}

// Helper function for test comparison
func jsonMarshal(v any) (string, error) {
	bytes, err := json.Marshal(v)
	return string(bytes), err
}

func TestMaskHTTPBodyBytes(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
		contains    []string
		notContains []string
	}{
		{
			name:        "JSON with password",
			contentType: "application/json",
			body:        `{"username":"john","password":"secret123"}`,
			contains:    []string{`"password":"****MASKED****"`},
			notContains: []string{"secret123"},
		},
		{
			name:        "Form with password",
			contentType: "application/x-www-form-urlencoded",
			body:        "username=john&password=secret123",
			contains:    []string{"password=%2A%2A%2A%2AMASKED%2A%2A%2A%2A"},
			notContains: []string{"secret123"},
		},
		{
			name:        "Multipart form data",
			contentType: "multipart/form-data",
			body:        "some data",
			contains:    []string{"multipart form data - not logged"},
			notContains: []string{"some data"},
		},
		{
			name:        "Plain text - no masking",
			contentType: "text/plain",
			body:        "Hello world",
			contains:    []string{"Hello world"},
			notContains: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskHTTPBodyBytes(tt.contentType, []byte(tt.body))
			resultStr := string(result)

			for _, substr := range tt.contains {
				if !strings.Contains(resultStr, substr) {
					t.Errorf("MaskRequestBodyBytes() should contain %q, got: %s", substr, resultStr)
				}
			}

			for _, substr := range tt.notContains {
				if strings.Contains(resultStr, substr) {
					t.Errorf("MaskRequestBodyBytes() should NOT contain %q, got: %s", substr, resultStr)
				}
			}
		})
	}
}

func TestMaskHTTPHeaders(t *testing.T) {
	tests := []struct {
		name        string
		headers     map[string]string
		expectMask  map[string]string // headers that should be masked with their expected values
		expectPlain map[string]string // headers that should remain plain
	}{
		{
			name: "non-sensitive headers only",
			headers: map[string]string{
				"Content-Type":   "application/json",
				"User-Agent":     "TestClient/1.0",
				"Accept":         "application/json",
				"X-Request-ID":   "12345",
				"Content-Length": "100",
			},
			expectMask: map[string]string{},
			expectPlain: map[string]string{
				"Content-Type":   "application/json",
				"User-Agent":     "TestClient/1.0",
				"Accept":         "application/json",
				"X-Request-ID":   "12345",
				"Content-Length": "100",
			},
		},
		{
			name: "authorization header - keep first 10",
			headers: map[string]string{
				"Authorization": "Bearer abc123xyz789def456",
				"Content-Type":  "application/json",
			},
			expectMask: map[string]string{
				"Authorization": "Bearer abc**********",
			},
			expectPlain: map[string]string{
				"Content-Type": "application/json",
			},
		},
		{
			name: "api key headers - keep first 4",
			headers: map[string]string{
				"apikey":       "sk-1234567890abcdef",
				"access_token": "key-abcdefghij1234",
				"client_id":    "client-xyz123abc",
			},
			expectMask: map[string]string{
				"apikey":       "sk-1****",
				"access_token": "key-****",
			},
			expectPlain: map[string]string{
				"client_id": "client-xyz123abc", // client_id is not in sensitive patterns
			},
		},
		{
			name: "multiple auth tokens - keep first 4",
			headers: map[string]string{
				"X-Access-Token":  "access-token-12345678",
				"X-Refresh-Token": "refresh-token-abcdefgh",
				"User-Agent":      "TestClient/1.0",
			},
			expectMask: map[string]string{
				"X-Access-Token":  "acce****",
				"X-Refresh-Token": "refr****",
			},
			expectPlain: map[string]string{
				"User-Agent": "TestClient/1.0",
			},
		},
		{
			name: "password header - mask all",
			headers: map[string]string{
				"X-Password": "mysecretpassword123",
				"X-Username": "john.doe",
			},
			expectMask: map[string]string{
				"X-Password": "****MASKED****",
			},
			expectPlain: map[string]string{
				"X-Username": "john.doe",
			},
		},
		{
			name: "client secret - mask all",
			headers: map[string]string{
				"Client-Secret": "super-secret-value-123",
				"Client-ID":     "client-12345",
			},
			expectMask: map[string]string{
				"Client-Secret": "****MASKED****",
			},
			expectPlain: map[string]string{
				"Client-ID": "client-12345",
			},
		},
		{
			name: "mixed sensitive and non-sensitive headers",
			headers: map[string]string{
				"Content-Type":    "application/json",
				"Authorization":   "Bearer token123456789",
				"X-ApiKey":        "apikey-abcdefgh",
				"User-Agent":      "TestClient/1.0",
				"X-ClientSecret":  "secret123",
				"Accept":          "*/*",
			},
			expectMask: map[string]string{
				"Authorization":  "Bearer tok**********",
				"X-ApiKey":       "apik****",
				"X-ClientSecret": "****MASKED****",
			},
			expectPlain: map[string]string{
				"Content-Type": "application/json",
				"User-Agent":   "TestClient/1.0",
				"Accept":       "*/*",
			},
		},
		{
			name:        "empty headers",
			headers:     map[string]string{},
			expectMask:  map[string]string{},
			expectPlain: map[string]string{},
		},
		{
			name: "case insensitive matching",
			headers: map[string]string{
				"AUTHORIZATION": "Bearer token123",
				"x-apikey":      "key123456",
				"Content-Type":  "application/json",
			},
			expectMask: map[string]string{
				"AUTHORIZATION": "Bearer tok**********",
				"x-apikey":      "key1****",
			},
			expectPlain: map[string]string{
				"Content-Type": "application/json",
			},
		},
		{
			name: "short sensitive values",
			headers: map[string]string{
				"Authorization": "abc",
				"X-ApiKey":      "key",
				"X-Password":    "pw",
			},
			expectMask: map[string]string{
				"Authorization": "abc",            // Too short to mask (< 10 chars)
				"X-ApiKey":      "key",            // Too short to mask (< 4 chars)
				"X-Password":    "****MASKED****", // MaskAll doesn't depend on length
			},
			expectPlain: map[string]string{},
		},
		{
			name: "empty sensitive header values",
			headers: map[string]string{
				"Authorization": "",
				"Content-Type":  "application/json",
			},
			expectMask: map[string]string{
				"Authorization": "",
			},
			expectPlain: map[string]string{
				"Content-Type": "application/json",
			},
		},
		{
			name: "authorization-customer header - keep first 10",
			headers: map[string]string{
				"Authorization-Customer": "CustomerToken1234567890",
				"Content-Type":           "application/json",
			},
			expectMask: map[string]string{
				"Authorization-Customer": "CustomerTo**********",
			},
			expectPlain: map[string]string{
				"Content-Type": "application/json",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create http.Header from test input
			headers := http.Header{}
			for k, v := range tt.headers {
				headers.Set(k, v)
			}

			// Call the function
			result := MaskHTTPHeaders(headers)

			// Check masked headers
			for key, expectedValue := range tt.expectMask {
				actualValue := result.Get(key)
				if actualValue != expectedValue {
					t.Errorf("MaskHTTPHeaders() header %q = %q, want %q", key, actualValue, expectedValue)
				}
			}

			// Check plain headers
			for key, expectedValue := range tt.expectPlain {
				actualValue := result.Get(key)
				if actualValue != expectedValue {
					t.Errorf("MaskHTTPHeaders() header %q = %q, want %q (should not be masked)", key, actualValue, expectedValue)
				}
			}

			// Verify all headers are present
			totalExpected := len(tt.expectMask) + len(tt.expectPlain)
			actualCount := len(result)
			if actualCount != totalExpected {
				t.Errorf("MaskHTTPHeaders() returned %d headers, want %d", actualCount, totalExpected)
			}
		})
	}
}
