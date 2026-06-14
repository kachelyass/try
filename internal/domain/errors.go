package domain

import "strings"

func NormalizeError(raw string) NormalizedError {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "timeout"), strings.Contains(lower, "deadline"):
		return NormalizedError{Code: "EXTERNAL_TIMEOUT", Message: "marketplace adapter timed out"}
	case strings.Contains(lower, "not found"), strings.Contains(lower, "404"):
		return NormalizedError{Code: "EXTERNAL_ORDER_NOT_FOUND", Message: "external order was not found"}
	case strings.Contains(lower, "auth"), strings.Contains(lower, "401"), strings.Contains(lower, "403"):
		return NormalizedError{Code: "EXTERNAL_AUTH_FAILED", Message: "marketplace adapter authorization failed"}
	default:
		return NormalizedError{Code: "EXTERNAL_UNKNOWN", Message: "marketplace adapter returned an unknown error"}
	}
}
