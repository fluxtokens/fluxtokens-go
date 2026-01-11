package fluxtokens

import "fmt"

// FluxTokensError is the base error type.
type FluxTokensError struct {
	Message string
	Status  int
}

func (e *FluxTokensError) Error() string {
	return fmt.Sprintf("fluxtokens: %s (status %d)", e.Message, e.Status)
}

// AuthenticationError is returned when authentication fails (401).
type AuthenticationError struct {
	Message string
}

func (e *AuthenticationError) Error() string {
	return fmt.Sprintf("fluxtokens: authentication error: %s", e.Message)
}

// RateLimitError is returned when rate limit is exceeded (429).
type RateLimitError struct {
	Message    string
	RetryAfter int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("fluxtokens: rate limit exceeded: %s", e.Message)
}

// InsufficientBalanceError is returned when balance is insufficient (402).
type InsufficientBalanceError struct {
	Message string
}

func (e *InsufficientBalanceError) Error() string {
	return fmt.Sprintf("fluxtokens: insufficient balance: %s", e.Message)
}

// BadRequestError is returned when the request is invalid (400).
type BadRequestError struct {
	Message string
	Code    string
	Param   string
}

func (e *BadRequestError) Error() string {
	return fmt.Sprintf("fluxtokens: bad request: %s", e.Message)
}

// InternalServerError is returned when a server error occurs (500+).
type InternalServerError struct {
	Message string
}

func (e *InternalServerError) Error() string {
	return fmt.Sprintf("fluxtokens: internal server error: %s", e.Message)
}

// IsAuthenticationError checks if the error is an authentication error.
func IsAuthenticationError(err error) bool {
	_, ok := err.(*AuthenticationError)
	return ok
}

// IsRateLimitError checks if the error is a rate limit error.
func IsRateLimitError(err error) bool {
	_, ok := err.(*RateLimitError)
	return ok
}

// IsInsufficientBalanceError checks if the error is an insufficient balance error.
func IsInsufficientBalanceError(err error) bool {
	_, ok := err.(*InsufficientBalanceError)
	return ok
}

// IsBadRequestError checks if the error is a bad request error.
func IsBadRequestError(err error) bool {
	_, ok := err.(*BadRequestError)
	return ok
}

// IsInternalServerError checks if the error is an internal server error.
func IsInternalServerError(err error) bool {
	_, ok := err.(*InternalServerError)
	return ok
}
