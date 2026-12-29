package aiutils

import "fmt"

// AiUtilsError is the base error for all SDK errors.
type AiUtilsError struct {
	Message    string
	StatusCode int
}

func (e *AiUtilsError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("aiutils: %s (HTTP %d)", e.Message, e.StatusCode)
	}
	return fmt.Sprintf("aiutils: %s", e.Message)
}

// AuthenticationError indicates an invalid or expired API key (HTTP 401).
type AuthenticationError struct{ AiUtilsError }

// InsufficientDTError indicates not enough DT balance (HTTP 402).
type InsufficientDTError struct{ AiUtilsError }

// ForbiddenError indicates a scope or IP restriction violation (HTTP 403).
type ForbiddenError struct{ AiUtilsError }

// RateLimitError indicates too many requests (HTTP 429).
type RateLimitError struct {
	AiUtilsError
	RetryAfter string
}

// APIError is a generic API error for any 4xx/5xx not covered by a specific type.
type APIError struct{ AiUtilsError }

// ProviderError indicates the upstream AI provider returned an error (HTTP 502/503).
type ProviderError struct{ AiUtilsError }

func classifyError(statusCode int, message string, retryAfter string) error {
	switch statusCode {
	case 401:
		return &AuthenticationError{AiUtilsError{Message: message, StatusCode: 401}}
	case 402:
		return &InsufficientDTError{AiUtilsError{Message: message, StatusCode: 402}}
	case 403:
		return &ForbiddenError{AiUtilsError{Message: message, StatusCode: 403}}
	case 429:
		return &RateLimitError{
			AiUtilsError: AiUtilsError{Message: message, StatusCode: 429},
			RetryAfter:   retryAfter,
		}
	case 502, 503:
		return &ProviderError{AiUtilsError{Message: message, StatusCode: statusCode}}
	default:
		return &APIError{AiUtilsError{Message: message, StatusCode: statusCode}}
	}
}
