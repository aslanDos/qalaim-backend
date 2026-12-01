package problem

import (
	"encoding/json"
	"net/http"
)

// ContentType is the RFC 9457 Problem Details media type.
const ContentType = "application/problem+json"

// Stable machine-readable error codes for platform HTTP responses.
const (
	CodeInvalidRequest       = "INVALID_REQUEST"
	CodeValidationFailed     = "VALIDATION_FAILED"
	CodeUnauthorized         = "UNAUTHORIZED"
	CodeNotFound             = "NOT_FOUND"
	CodeMethodNotAllowed     = "METHOD_NOT_ALLOWED"
	CodeConflict             = "CONFLICT"
	CodeRequestTooLarge      = "REQUEST_TOO_LARGE"
	CodeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
	CodeInternalError        = "INTERNAL_ERROR"
	CodeBadGateway           = "BAD_GATEWAY"
	CodeServiceUnavailable   = "SERVICE_UNAVAILABLE"
)

// Problem represents an RFC 9457 Problem Details payload.
type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail"`
	Code      string `json:"code"`
	RequestID string `json:"request_id,omitempty"`
}

// Write serializes p as RFC 9457 Problem Details JSON to w.
func Write(w http.ResponseWriter, r *http.Request, p Problem) {
	if p.RequestID == "" {
		if reqID := w.Header().Get("X-Request-ID"); reqID != "" {
			p.RequestID = reqID
		} else if r != nil {
			p.RequestID = r.Header.Get("X-Request-ID")
		}
	}

	w.Header().Set("Content-Type", ContentType)
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

func BadRequest(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:invalid-request",
		Title:  "Bad Request",
		Status: http.StatusBadRequest,
		Detail: detail,
		Code:   CodeInvalidRequest,
	}
}

func ValidationFailed(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:validation-failed",
		Title:  "Unprocessable Entity",
		Status: http.StatusUnprocessableEntity,
		Detail: detail,
		Code:   CodeValidationFailed,
	}
}

func Unauthorized(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:unauthorized",
		Title:  "Unauthorized",
		Status: http.StatusUnauthorized,
		Detail: detail,
		Code:   CodeUnauthorized,
	}
}

func Conflict(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:conflict",
		Title:  "Conflict",
		Status: http.StatusConflict,
		Detail: detail,
		Code:   CodeConflict,
	}
}

func NotFound(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:not-found",
		Title:  "Not Found",
		Status: http.StatusNotFound,
		Detail: detail,
		Code:   CodeNotFound,
	}
}

func MethodNotAllowed(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:method-not-allowed",
		Title:  "Method Not Allowed",
		Status: http.StatusMethodNotAllowed,
		Detail: detail,
		Code:   CodeMethodNotAllowed,
	}
}

func RequestTooLarge(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:request-too-large",
		Title:  "Payload Too Large",
		Status: http.StatusRequestEntityTooLarge,
		Detail: detail,
		Code:   CodeRequestTooLarge,
	}
}

func UnsupportedMediaType(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:unsupported-media-type",
		Title:  "Unsupported Media Type",
		Status: http.StatusUnsupportedMediaType,
		Detail: detail,
		Code:   CodeUnsupportedMediaType,
	}
}

func InternalError() Problem {
	return Problem{
		Type:   "urn:qalaim:errors:internal-error",
		Title:  "Internal Server Error",
		Status: http.StatusInternalServerError,
		Detail: "An unexpected error occurred.",
		Code:   CodeInternalError,
	}
}

func BadGateway(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:bad-gateway",
		Title:  "Bad Gateway",
		Status: http.StatusBadGateway,
		Detail: detail,
		Code:   CodeBadGateway,
	}
}

func ServiceUnavailable(detail string) Problem {
	return Problem{
		Type:   "urn:qalaim:errors:service-unavailable",
		Title:  "Service Unavailable",
		Status: http.StatusServiceUnavailable,
		Detail: detail,
		Code:   CodeServiceUnavailable,
	}
}
