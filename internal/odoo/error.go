package odoo

import (
	"errors"
	"fmt"
)

// Kind identifies the machine-readable error category for CLI JSON stderr output.
type Kind string

const (
	KindConfig             Kind = "config"
	KindTransport          Kind = "transport"
	KindOdoo               Kind = "odoo"
	KindUnexpectedResponse Kind = "unexpected_response"
	KindMissing            Kind = "missing"
	KindDecode             Kind = "decode"
)

// Error represents everything that can go wrong while talking to Odoo.
type Error struct {
	Kind      Kind   `json:"kind"`
	Status    int    `json:"status,omitempty"`
	Name      string `json:"name,omitempty"`
	Message   string `json:"message"`
	Model     string `json:"model,omitempty"`
	RawID     int64  `json:"id,omitempty"`
	Arguments []any  `json:"arguments,omitempty"`
	Debug     string `json:"debug,omitempty"`
	Body      string `json:"body,omitempty"`
	Err       error  `json:"-"`
}

func (e *Error) Error() string {
	switch e.Kind {
	case KindConfig:
		return fmt.Sprintf("configuration error: %s", e.Message)
	case KindTransport:
		return fmt.Sprintf("transport error: %s", e.Message)
	case KindOdoo:
		return fmt.Sprintf("Odoo error %d: %s", e.Status, e.Message)
	case KindUnexpectedResponse:
		return fmt.Sprintf("unexpected response (%d): %s", e.Status, e.Body)
	case KindMissing:
		return fmt.Sprintf("%s %d not found", e.Model, e.RawID)
	case KindDecode:
		return fmt.Sprintf("could not decode the response: %s", e.Message)
	default:
		return e.Message
	}
}

func (e *Error) Unwrap() error { return e.Err }

// IsUnauthorized reports whether this is an authentication failure.
func (e *Error) IsUnauthorized() bool {
	return e.Kind == KindOdoo && (e.Status == 401 || len(e.Name) >= 12 && e.Name[len(e.Name)-12:] == "Unauthorized")
}

// IsNotFound reports whether the model, method, or record did not exist.
func (e *Error) IsNotFound() bool {
	return e.Kind == KindMissing || (e.Kind == KindOdoo && e.Status == 404)
}

// IsRetryable reports whether a read operation may be retried once.
func (e *Error) IsRetryable() bool {
	if e.Kind == KindTransport {
		return true
	}
	if e.Kind == KindOdoo || e.Kind == KindUnexpectedResponse {
		return e.Status >= 502 && e.Status <= 504
	}
	return false
}

// AsError extracts *Error from an error chain.
func AsError(err error) (*Error, bool) {
	var oe *Error
	if errors.As(err, &oe) {
		return oe, true
	}
	return nil, false
}

func truncate(s string) string {
	const limit = 4096
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "... (truncated)"
}
