package game

import "fmt"

// RuleError is returned when a request violates a game rule.
type RuleError struct {
	Code    string
	Message string
}

func (e *RuleError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewRuleError constructs a RuleError with the provided code and message.
func NewRuleError(code, message string) error {
	return &RuleError{Code: code, Message: message}
}

// IsRuleError checks if err is a RuleError.
func IsRuleError(err error) bool {
	_, ok := err.(*RuleError)
	return ok
}
