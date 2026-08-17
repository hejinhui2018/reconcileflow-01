package domain

import "fmt"

// Reason is an actionable explanation for a malformed or rejected record. It
// implements error so it can flow through normal error paths while preserving
// a stable machine-readable code.
type Reason struct {
	Code    string
	Message string
}

// Error makes Reason satisfy the error interface.
func (r Reason) Error() string {
	if r.Code == "" {
		return r.Message
	}
	return fmt.Sprintf("%s: %s", r.Code, r.Message)
}

// NewReason constructs a Reason.
func NewReason(code, message string) Reason {
	return Reason{Code: code, Message: message}
}
