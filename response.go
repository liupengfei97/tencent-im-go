package im

type BaseResponse struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	RequestId    string `json:"RequestId,omitempty"`
}

func (r *BaseResponse) IsSuccess() bool {
	return r.ErrorCode == 0 && r.ActionStatus == "OK"
}

func (r *BaseResponse) ToError() *IMError {
	if r.IsSuccess() {
		return nil
	}
	return &IMError{
		ErrorCode: r.ErrorCode,
		ErrorInfo: r.ErrorInfo,
		RequestID: r.RequestId,
	}
}
