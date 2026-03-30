package account

type BaseResponse struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	RequestId    string `json:"RequestId,omitempty"`
}

func (r *BaseResponse) IsSuccess() bool {
	return r.ErrorCode == 0 && r.ActionStatus == "OK"
}

type ImportRequest struct {
	UserID  string `json:"UserID"`
	Nick    string `json:"Nick,omitempty"`
	FaceURL string `json:"FaceUrl,omitempty"`
}

type ImportResponse struct {
	BaseResponse
	UserID string `json:"UserID"`
}

type MultiImportRequest struct {
	Accounts []string `json:"Accounts"`
}

type MultiImportResponse struct {
	BaseResponse
	FailAccounts []string `json:"FailAccounts,omitempty"`
}

type DeleteRequest struct {
	DeleteUsers []string `json:"DeleteItems"`
}

type DeleteResponse struct {
	BaseResponse
}

type CheckRequest struct {
	CheckUsers []string `json:"CheckItems"`
}

type CheckResponse struct {
	BaseResponse
	Users []CheckResult `json:"UserItem"`
}

type CheckResult struct {
	UserID string `json:"UserID"`
	Status string `json:"ResultCode"`
}

type KickRequest struct {
	UserID string `json:"UserID"`
}

type KickResponse struct {
	BaseResponse
}

type QueryOnlineStatusRequest struct {
	ToAccounts []string `json:"To_Accounts"`
}

type QueryOnlineStatusResponse struct {
	BaseResponse
	OnlineStatus []OnlineStatus `json:"QueryResult"`
}

type OnlineStatus struct {
	UserID        string `json:"UserID"`
	Status        string `json:"Status"`
	Detail        string `json:"Detail,omitempty"`
	ConnectStatus string `json:"ConnInfo"`
	Kick          string `json:"Kick"`
}
