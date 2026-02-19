package utils

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// MaskingStrategy defines how a sensitive field should be masked
type MaskingStrategy int

const (
	// MaskStrategyAll completely masks the value using MaskAll
	MaskStrategyAll MaskingStrategy = iota
	// MaskStrategyKeepLast4 masks the beginning, keeping last 4 characters
	MaskStrategyKeepLast4
	// MaskStrategyKeepLast keeps the last N characters (for emails, domains)
	MaskStrategyKeepLast
	// MaskStrategyKeepFirst4 masks the end, keeping first 4 characters
	MaskStrategyKeepFirst4
	// MaskStrategyKeep10 keeps the first 10 characters (for Authorization headers)
	MaskStrategyKeep10
)

// FieldMaskConfig defines the masking strategy for a specific field pattern
type FieldMaskConfig struct {
	Pattern  string
	Strategy MaskingStrategy
	KeepN    int // Number of characters to keep (used with KeepLast/KeepFirst strategies)
}

// DefaultFieldMaskConfigs contains default masking strategies for common sensitive fields.
//
// NOTE: The only instance at which this construct is called is when calling GetMaskingStrategy.
// That function lowercase the key-strings, so technically this is case insensitive. However,
// more specific pattern needs to appear first (priority based on index).
//
// ex:
//
//	{Pattern: "password", Strategy: MaskStrategyAll},   // this needs to come first
//	{Pattern: "pass", Strategy: MaskStrategyAll},       // before this
var DefaultFieldMaskConfigs = []FieldMaskConfig{
	// Completely mask passwords and secrets
	{Pattern: "password", Strategy: MaskStrategyAll},
	{Pattern: "passwd", Strategy: MaskStrategyAll},
	{Pattern: "pwd", Strategy: MaskStrategyAll},
	{Pattern: "secret", Strategy: MaskStrategyAll},
	{Pattern: "privatekey", Strategy: MaskStrategyAll},
	{Pattern: "private-key", Strategy: MaskStrategyAll},
	{Pattern: "private_key", Strategy: MaskStrategyAll},
	{Pattern: "pin", Strategy: MaskStrategyAll},
	{Pattern: "otp", Strategy: MaskStrategyAll},
	{Pattern: "cvv", Strategy: MaskStrategyAll},
	{Pattern: "cvc", Strategy: MaskStrategyAll},

	// Keep last 4 for credit cards
	{Pattern: "creditCard", Strategy: MaskStrategyKeepLast4},
	{Pattern: "credit-card", Strategy: MaskStrategyKeepLast4},
	{Pattern: "credit_card", Strategy: MaskStrategyKeepLast4},
	{Pattern: "cardnumber", Strategy: MaskStrategyKeepLast4},
	{Pattern: "card-number", Strategy: MaskStrategyKeepLast4},
	{Pattern: "card_number", Strategy: MaskStrategyKeepLast4},
	{Pattern: "card", Strategy: MaskStrategyKeepLast4},

	// Keep first 10 for Authorization headers (more specific patterns first)
	{Pattern: "authorization-customer", Strategy: MaskStrategyKeep10},
	{Pattern: "authorization", Strategy: MaskStrategyKeep10},

	// Keep first 4 for tokens/API keys (to help identify which token)
	{Pattern: "token", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "apikey", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "api-key", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "api_key", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "accesstoken", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "access-token", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "access_token", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "refreshtoken", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "refresh-token", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "refresh_token", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "auth", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "clientkey", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "client-key", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "client_key", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "clientsecret", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "client-secret", Strategy: MaskStrategyKeepFirst4},
	{Pattern: "client_secret", Strategy: MaskStrategyKeepFirst4},

	// SSN - completely mask
	{Pattern: "ssn", Strategy: MaskStrategyAll},
	{Pattern: "social_security", Strategy: MaskStrategyAll},
	{Pattern: "social-security", Strategy: MaskStrategyAll},
	{Pattern: "socialsecurity", Strategy: MaskStrategyAll},
}

// GetMaskingStrategy returns the masking strategy for a given field name
func GetMaskingStrategy(fieldName string) (strategy MaskingStrategy, keep int, isSensitive bool) {
	lowerField := strings.ToLower(fieldName)
	for _, config := range DefaultFieldMaskConfigs {
		if strings.Contains(lowerField, config.Pattern) {
			return config.Strategy, config.KeepN, true
		}
	}
	return MaskStrategyAll, 0, false
}

// IsSensitiveField checks if a field name matches sensitive patterns
func IsSensitiveField(fieldName string) bool {
	_, _, isSensitive := GetMaskingStrategy(fieldName)
	return isSensitive
}

// MaskHTTPBodyBytes masks sensitive fields in the request body bytes
// This is designed to work with existing middleware that already read the body
// Returns masked body bytes ready for logging
func MaskHTTPBodyBytes(contentType string, bodyBytes []byte) []byte {
	// If body is empty, return as-is
	if len(bodyBytes) == 0 {
		return bodyBytes
	}

	return maskBodyByContentType(contentType, bodyBytes)
}

// maskBodyByContentType masks body bytes based on content type
func maskBodyByContentType(contentType string, bodyBytes []byte) []byte {
	var maskedBody string

	// Handle different content types
	switch {
	case strings.Contains(contentType, "application/json"):
		maskedBody, _ = MaskJSONBytes(bodyBytes)
	case strings.Contains(contentType, "application/x-www-form-urlencoded"):
		maskedBody, _ = maskFormBody(bodyBytes)
	case strings.Contains(contentType, "multipart/form-data"):
		// For multipart, just indicate presence without logging actual content
		maskedBody = "[multipart form data - not logged]"
	default:
		// For non-JSON/non-form content, return as-is (could be HTML, XML, plain text, etc.)
		return bodyBytes
	}

	return []byte(maskedBody)
}

// MaskJSONBytes masks sensitive fields in a JSON byte arrays
func MaskJSONBytes(bodyBytes []byte) (string, error) {
	var data any

	if err := json.Unmarshal(bodyBytes, &data); err != nil {
		// If it's not valid JSON, return as-is with error indicator
		return "[invalid JSON]", err
	}

	masked := maskValue(data)

	maskedBytes, err := json.Marshal(masked)
	if err != nil {
		return "", err
	}

	return string(maskedBytes), nil
}

// MaskHTTPHeaders masks the HTTP header, creating a new http.Header object
// with the masked values.
func MaskHTTPHeaders(headers http.Header) http.Header {
	result := http.Header{}

	for key := range headers {
		strategy, keepN, sensitive := GetMaskingStrategy(key)
		if sensitive {
			// mask the value, if it fails, just mask them all
			valStr, ok := applyMaskingStrategy(headers.Get(key), strategy, keepN).(string)
			if ok {
				result.Set(key, valStr)
			} else {
				result.Set(key, MaskAll(headers.Get(key)))
			}
		} else {
			result.Set(key, headers.Get(key))
		}
	}

	return result
}

// applyMaskingStrategy applies the appropriate masking function based on strategy
func applyMaskingStrategy(value any, strategy MaskingStrategy, keepN int) any {
	// Only mask string values
	strValue, ok := value.(string)
	if !ok {
		// For non-string values (numbers, booleans), just mask completely
		return MaskAll("")
	}

	switch strategy {
	case MaskStrategyAll:
		return MaskAll(strValue)
	case MaskStrategyKeepLast4:
		return MaskBeginning(strValue, 4)
	case MaskStrategyKeepFirst4:
		return MaskEnd(strValue, 4)
	case MaskStrategyKeep10:
		return MaskEnd(strValue, 10)
	case MaskStrategyKeepLast:
		if keepN > 0 {
			return MaskBeginning(strValue, keepN)
		}
		return MaskAll(strValue)
	default:
		return MaskAll(strValue)
	}
}

// maskValue recursively masks sensitive values in JSON structures
func maskValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		// Handle JSON objects
		masked := make(map[string]any)
		for key, value := range val {
			if strategy, keepN, isSensitive := GetMaskingStrategy(key); isSensitive {
				masked[key] = applyMaskingStrategy(value, strategy, keepN)
			} else {
				masked[key] = maskValue(value)
			}
		}
		return masked

	case []any:
		// Handle JSON arrays
		masked := make([]any, len(val))
		for i, item := range val {
			masked[i] = maskValue(item)
		}
		return masked

	default:
		// Primitives (string, number, bool, null) - return as-is
		return val
	}
}

// maskFormBody masks sensitive fields in form-encoded body
func maskFormBody(bodyBytes []byte) (string, error) {
	values, err := url.ParseQuery(string(bodyBytes))
	if err != nil {
		return "[invalid form data]", err
	}

	masked := url.Values{}
	for key, vals := range values {
		if strategy, keepN, isSensitive := GetMaskingStrategy(key); isSensitive {
			// Apply masking to each value in the array
			maskedVals := make([]string, len(vals))
			for i, val := range vals {
				maskedValue := applyMaskingStrategy(val, strategy, keepN)
				maskedVals[i] = maskedValue.(string)
			}
			masked[key] = maskedVals
		} else {
			masked[key] = vals
		}
	}

	return masked.Encode(), nil
}
