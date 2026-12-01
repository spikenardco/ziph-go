package ziph

import "fmt"

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	Timestamp string `json:"timestamp"`
	RequestID string `json:"request_id,omitempty"`
}

type Error struct {
	Status  int
	Code    string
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
