package im

import "fmt"

type IMError struct {
	ErrorCode int    `json:"ErrorCode"`
	ErrorInfo string `json:"ErrorInfo"`
	RequestID string `json:"RequestId,omitempty"`
}

func (e *IMError) Error() string {
	return fmt.Sprintf("IMError: Code=%d, Info=%s, RequestID=%s", e.ErrorCode, e.ErrorInfo, e.RequestID)
}

func NewIMError(errorCode int, errorInfo, requestID string) *IMError {
	return &IMError{
		ErrorCode: errorCode,
		ErrorInfo: errorInfo,
		RequestID: requestID,
	}
}

var (
	ErrInvalidConfig     = fmt.Errorf("invalid config: missing required fields")
	ErrRequestTimeout    = fmt.Errorf("request timeout")
	ErrRateLimitExceeded = fmt.Errorf("rate limit exceeded")
	ErrInvalidUserSig    = fmt.Errorf("invalid UserSig")
)
