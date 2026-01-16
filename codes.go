package errors

// This file defines a set of standard, generic error codes, primarily for HTTP statuses.
// A full application-specific error code is usually composed of:
// Service Code (3 digits) + Module Code (3 digits) + Error Code (4 digits)
// For these generic codes, we use simplified integers that can be easily mapped to HTTP statuses.

const (
	ErrCodeOK = 0 // Success

	// --- Client Errors (4xx) ---
	ErrCodeBadRequest         = 400
	ErrCodeUnauthorized       = 401
	ErrCodeForbidden          = 403
	ErrCodeNotFound           = 404
	ErrCodeMethodNotAllowed   = 405
	ErrCodeConflict           = 409
	ErrCodeTooManyRequests    = 429

	// --- Server Errors (5xx) ---
	ErrCodeInternalServer     = 500
	ErrCodeNotImplemented     = 501
	ErrCodeServiceUnavailable = 503
	ErrCodeGatewayTimeout     = 504
)