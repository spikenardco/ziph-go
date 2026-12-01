package ziph

import "fmt"

// ErrorCode identifies an API failure. Unknown future codes are preserved.
type ErrorCode string

const (
	ErrorCodeAuthRequired                ErrorCode = "AUTH_REQUIRED"
	ErrorCodeForbidden                   ErrorCode = "FORBIDDEN"
	ErrorCodeRateLimited                 ErrorCode = "RATE_LIMITED"
	ErrorCodeMessageQuotaExceeded        ErrorCode = "MESSAGE_QUOTA_EXCEEDED"
	ErrorCodePlanExpired                 ErrorCode = "PLAN_EXPIRED"
	ErrorCodeNumberLimitExceeded         ErrorCode = "NUMBER_LIMIT_EXCEEDED"
	ErrorCodeBillingConflict             ErrorCode = "BILLING_CONFLICT"
	ErrorCodeValidationError             ErrorCode = "VALIDATION_ERROR"
	ErrorCodeNotFound                    ErrorCode = "NOT_FOUND"
	ErrorCodeMethodNotAllowed            ErrorCode = "METHOD_NOT_ALLOWED"
	ErrorCodeConflict                    ErrorCode = "CONFLICT"
	ErrorCodeChannelDisconnected         ErrorCode = "CHANNEL_DISCONNECTED"
	ErrorCodeProviderUnavailable         ErrorCode = "PROVIDER_UNAVAILABLE"
	ErrorCodeProviderTimeout             ErrorCode = "PROVIDER_TIMEOUT"
	ErrorCodeProviderRejected            ErrorCode = "PROVIDER_REJECTED"
	ErrorCodeSendOutcomeUnknown          ErrorCode = "SEND_OUTCOME_UNKNOWN"
	ErrorCodeIdempotencyConflict         ErrorCode = "IDEMPOTENCY_CONFLICT"
	ErrorCodeChannelTypeUnavailable      ErrorCode = "CHANNEL_TYPE_UNAVAILABLE"
	ErrorCodeChannelTypeMismatch         ErrorCode = "CHANNEL_TYPE_MISMATCH"
	ErrorCodeMessageTypeUnavailable      ErrorCode = "MESSAGE_TYPE_UNAVAILABLE"
	ErrorCodeConnectionMethodUnsupported ErrorCode = "CONNECTION_METHOD_UNSUPPORTED"
	ErrorCodeInternalServerError         ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrorCodeServiceUnavailable          ErrorCode = "SERVICE_UNAVAILABLE"
)

type APIError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

type Meta struct {
	Timestamp string `json:"timestamp"`
	RequestID string `json:"request_id,omitempty"`
}

// Error is an unsuccessful HTTP response containing a valid API error envelope.
// Network and malformed-response errors are not wrapped as Error.
type Error struct {
	Status  int
	Code    ErrorCode
	Meta    *Meta
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf(
		"ziph: %s (HTTP %d, code: %s)",
		e.Message,
		e.Status,
		e.Code,
	)
}
