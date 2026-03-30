package message

type BaseResponse struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	RequestId    string `json:"RequestId,omitempty"`
}

type SendC2CRequest struct {
	SyncOtherMachine int       `json:"SyncOtherMachine,omitempty"`
	FromAccount      string    `json:"From_Account"`
	ToAccount        string    `json:"To_Account"`
	MsgRandom        uint32    `json:"MsgRandom"`
	MsgBody          []MsgBody `json:"MsgBody"`
	CloudCustomData  string    `json:"CloudCustomData,omitempty"`
}

type MsgBody struct {
	MsgType    string     `json:"MsgType"`
	MsgContent MsgContent `json:"MsgContent"`
}

type MsgContent struct {
	Text string `json:"Text,omitempty"`
}

type SendC2CResponse struct {
	BaseResponse
	MsgKey string `json:"MsgKey"`
}

type BatchSendC2CRequest struct {
	SyncOtherMachine int       `json:"SyncOtherMachine,omitempty"`
	FromAccount      string    `json:"From_Account"`
	ToAccounts       []string  `json:"To_Accounts"`
	MsgRandom        uint32    `json:"MsgRandom"`
	MsgBody          []MsgBody `json:"MsgBody"`
	CloudCustomData  string    `json:"CloudCustomData,omitempty"`
}

type BatchSendC2CResponse struct {
	BaseResponse
	MsgKey           string   `json:"MsgKey"`
	SendFailAccounts []string `json:"SendFailAccounts,omitempty"`
}

type ImportC2CRequest struct {
	FromAccount     string    `json:"From_Account"`
	ToAccount       string    `json:"To_Account"`
	MsgRandom       uint32    `json:"MsgRandom"`
	MsgTimeStamp    int64     `json:"MsgTimeStamp"`
	MsgBody         []MsgBody `json:"MsgBody"`
	CloudCustomData string    `json:"CloudCustomData,omitempty"`
}

type ImportC2CResponse struct {
	BaseResponse
	MsgSeq  uint32 `json:"MsgSeq"`
	MsgTime int64  `json:"MsgTime"`
}

type GetRoamingMessagesRequest struct {
	FromAccount string `json:"From_Account"`
	ToAccount   string `json:"To_Account"`
	MaxMsgSeq   uint32 `json:"MaxMsgSeq,omitempty"`
	MinMsgSeq   uint32 `json:"MinMsgSeq,omitempty"`
	Num         int    `json:"Num"`
	LastMsgTime int64  `json:"LastMsgTime"`
}

type GetRoamingMessagesResponse struct {
	BaseResponse
	Complete    int              `json:"Complete"`
	LastMsgTime int64            `json:"LastMsgTime"`
	MsgNum      int              `json:"MsgNum"`
	Msgs        []RoamingMsgItem `json:"MsgList"`
}

type RoamingMsgItem struct {
	MsgSeq          uint32    `json:"MsgSeq"`
	MsgRandom       uint32    `json:"MsgRandom"`
	MsgTimeStamp    int64     `json:"MsgTimeStamp"`
	FromAccount     string    `json:"From_Account"`
	ToAccount       string    `json:"To_Account"`
	MsgBody         []MsgBody `json:"MsgBody"`
	CloudCustomData string    `json:"CloudCustomData,omitempty"`
}

type WithdrawC2CRequest struct {
	FromAccount string `json:"From_Account"`
	ToAccount   string `json:"To_Account"`
	MsgSeq      uint32 `json:"MsgSeq"`
	MsgRandom   uint32 `json:"MsgRandom"`
}

type WithdrawC2CResponse struct {
	BaseResponse
}

type SetMessageReadRequest struct {
	FromAccount string `json:"From_Account"`
	ToAccount   string `json:"To_Account"`
	MsgSeq      uint32 `json:"MsgSeq"`
}

type SetMessageReadResponse struct {
	BaseResponse
}

type ModifyC2CRequest struct {
	FromAccount     string    `json:"From_Account"`
	ToAccount       string    `json:"To_Account"`
	MsgSeq          uint32    `json:"MsgSeq"`
	MsgRandom       uint32    `json:"MsgRandom"`
	MsgBody         []MsgBody `json:"MsgBody"`
	CloudCustomData string    `json:"CloudCustomData,omitempty"`
}

type ModifyC2CResponse struct {
	BaseResponse
	MsgTime int64 `json:"MsgTime"`
}
