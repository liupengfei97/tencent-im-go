package mute

type BaseResponse struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	RequestId    string `json:"RequestId,omitempty"`
}

type SetNoSpeakingRequest struct {
	Account         string `json:"Account,omitempty"`
	C2CNoSpeaking   int    `json:"C2CNoSpeakingDays,omitempty"`
	GroupNoSpeaking int    `json:"GroupNoSpeakingDays,omitempty"`
}

type SetNoSpeakingResponse struct {
	BaseResponse
}

type GetNoSpeakingRequest struct {
	Account string `json:"Account"`
}

type GetNoSpeakingResponse struct {
	BaseResponse
	C2CNoSpeaking   int `json:"C2CNoSpeakingDays"`
	GroupNoSpeaking int `json:"GroupNoSpeakingDays"`
}
