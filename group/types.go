package group

type BaseResponse struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	RequestId    string `json:"RequestId,omitempty"`
}

type CreateGroupRequest struct {
	Owner_Account   string       `json:"Owner_Account"`
	Type            string       `json:"Type,omitempty"`
	GroupID         string       `json:"GroupId,omitempty"`
	Name            string       `json:"Name,omitempty"`
	Introduction    string       `json:"Introduction,omitempty"`
	Notification    string       `json:"Notification,omitempty"`
	FaceURL         string       `json:"FaceUrl,omitempty"`
	MaxMemberCount  int          `json:"MaxMemberCount,omitempty"`
	ApplyJoinOption string       `json:"ApplyJoinOption,omitempty"`
	ShutUpAllMember string       `json:"ShutUpAllMember,omitempty"`
	MemberList      []MemberItem `json:"MemberList,omitempty"`
}

type MemberItem struct {
	UserID   string `json:"Member_Account"`
	Role     string `json:"Role,omitempty"`
	JoinTime int    `json:"JoinTime,omitempty"`
	MsgSeq   uint32 `json:"MsgSeq,omitempty"`
	MsgFlag  string `json:"MsgFlag,omitempty"`
}

type AppDefinedData struct {
	Key   string `json:"Key"`
	Value string `json:"Value"`
}

type CreateGroupResponse struct {
	BaseResponse
	GroupID string `json:"GroupId"`
}

type GetGroupListRequest struct {
	Limit  int `json:"Limit,omitempty"`
	Offset int `json:"Offset,omitempty"`
}

type GetGroupListResponse struct {
	BaseResponse
	TotalCount  int           `json:"TotalCount"`
	GroupIDList []GroupIDItem `json:"GroupIdList"`
}

type GroupIDItem struct {
	GroupID string `json:"GroupId"`
}

type GetGroupInfoRequest struct {
	GroupIDList    []string        `json:"GroupIdList"`
	ResponseFilter *ResponseFilter `json:"ResponseFilter,omitempty"`
}

type ResponseFilter struct {
	GroupBaseInfoFilter []string `json:"GroupBaseInfoFilter,omitempty"`
	MemberInfoFilter    []string `json:"MemberInfoFilter,omitempty"`
}

type GetGroupInfoResponse struct {
	BaseResponse
	GroupList []GroupInfoItem `json:"GroupInfoList"`
}

type GroupInfoItem struct {
	GroupID         string           `json:"GroupId"`
	Type            int              `json:"Type"`
	Name            string           `json:"Name"`
	Introduction    string           `json:"Introduction"`
	Notification    string           `json:"Notification"`
	FaceURL         string           `json:"FaceUrl"`
	Owner_Account   string           `json:"Owner_Account"`
	CreateTime      int64            `json:"CreateTime"`
	LastInfoTime    int64            `json:"LastInfoTime"`
	LastMsgTime     int64            `json:"LastMsgTime"`
	MemberNum       int              `json:"MemberNum"`
	MaxMemberCount  int              `json:"MaxMemberCount"`
	ShutUpAllMember string           `json:"ShutUpAllMember"`
	ApplyJoinOption string           `json:"ApplyJoinOption"`
	MemberList      []MemberInfoItem `json:"MemberList"`
	AppDefinedData  []AppDefinedData `json:"AppDefinedData"`
}

type MemberInfoItem struct {
	UserID      string `json:"Member_Account"`
	Role        string `json:"Role"`
	JoinTime    int64  `json:"JoinTime"`
	LastMsgTime int64  `json:"LastMsgTime"`
	MsgSeq      uint32 `json:"MsgSeq"`
	MsgFlag     string `json:"MsgFlag"`
	NameCard    string `json:"NameCard"`
	ShutUpTime  int64  `json:"ShutUpTime"`
}

type GetGroupMemberInfoRequest struct {
	GroupID          string   `json:"GroupId"`
	Offset           int      `json:"Offset"`
	Limit            int      `json:"Limit"`
	MemberInfoFilter []string `json:"MemberInfoFilter,omitempty"`
}

type GetGroupMemberInfoResponse struct {
	BaseResponse
	MemberNum  int              `json:"MemberNum"`
	MemberList []MemberInfoItem `json:"MemberList"`
}

type ModifyGroupBaseInfoRequest struct {
	GroupID         string           `json:"GroupId"`
	Name            string           `json:"Name,omitempty"`
	Introduction    string           `json:"Introduction,omitempty"`
	Notification    string           `json:"Notification,omitempty"`
	FaceURL         string           `json:"FaceUrl,omitempty"`
	MaxMemberCount  int              `json:"MaxMemberCount,omitempty"`
	ShutUpAllMember string           `json:"ShutUpAllMember,omitempty"`
	ApplyJoinOption string           `json:"ApplyJoinOption,omitempty"`
	AppDefinedData  []AppDefinedData `json:"AppDefinedData,omitempty"`
}

type ModifyGroupBaseInfoResponse struct {
	BaseResponse
}

type AddGroupMemberRequest struct {
	GroupID    string       `json:"GroupId"`
	MemberList []MemberItem `json:"MemberList"`
}

type AddGroupMemberResponse struct {
	BaseResponse
	MemberList []MemberResultItem `json:"MemberList"`
}

type MemberResultItem struct {
	UserID     string `json:"Member_Account"`
	ResultCode int    `json:"ResultCode"`
}

type DeleteGroupMemberRequest struct {
	GroupID    string `json:"GroupId"`
	UserID     string `json:"Member_Account"`
	DeleteType string `json:"DeleteType,omitempty"`
}

type DeleteGroupMemberResponse struct {
	BaseResponse
}

type ModifyGroupMemberInfoRequest struct {
	GroupID              string           `json:"GroupId"`
	UserID               string           `json:"Member_Account"`
	Role                 string           `json:"Role,omitempty"`
	NameCard             string           `json:"NameCard,omitempty"`
	ShutUpTime           int64            `json:"ShutUpTime,omitempty"`
	AppMemberDefinedData []AppDefinedData `json:"AppMemberDefinedData,omitempty"`
}

type ModifyGroupMemberInfoResponse struct {
	BaseResponse
}

type DestroyGroupRequest struct {
	GroupID string `json:"GroupId"`
}

type DestroyGroupResponse struct {
	BaseResponse
}

type GetJoinedGroupListRequest struct {
	UserID          string `json:"UserID"`
	Offset          int    `json:"Offset"`
	Limit           int    `json:"Limit"`
	GroupTypeFilter string `json:"GroupTypeFilter,omitempty"`
}

type GetJoinedGroupListResponse struct {
	BaseResponse
	TotalCount  int               `json:"TotalCount"`
	GroupIDList []JoinedGroupItem `json:"GroupIdList"`
}

type JoinedGroupItem struct {
	GroupID   string `json:"GroupId"`
	Type      int    `json:"Type"`
	Name      string `json:"Name"`
	FaceURL   string `json:"FaceUrl"`
	Role      int    `json:"Role"`
	JoinTime  int64  `json:"JoinTime"`
	MemberNum int    `json:"MemberNum"`
}

type GetRoleInGroupRequest struct {
	GroupID string `json:"GroupId"`
	UserID  string `json:"UserID"`
}

type GetRoleInGroupResponse struct {
	BaseResponse
	Role int `json:"Role"`
}

type ForbidSendMsgRequest struct {
	GroupID    string `json:"GroupId"`
	UserID     string `json:"Member_Account"`
	ShutUpTime int64  `json:"ShutUpTime"`
}

type ForbidSendMsgResponse struct {
	BaseResponse
}

type GetGroupMutedAccountRequest struct {
	GroupID string `json:"GroupId"`
}

type GetGroupMutedAccountResponse struct {
	BaseResponse
	MutedAccountList []MutedAccountItem `json:"MutedAccountList"`
}

type MutedAccountItem struct {
	UserID     string `json:"UserID"`
	ShutUpTime int64  `json:"ShutUpTime"`
}

type MsgBody struct {
	MsgType    string     `json:"MsgType"`
	MsgContent MsgContent `json:"MsgContent"`
}

type MsgContent struct {
	Text string `json:"Text,omitempty"`
}

type SendGroupMessageRequest struct {
	GroupID         string    `json:"GroupId"`
	Sender_Account  string    `json:"Sender_Account"`
	MsgRandom       uint32    `json:"MsgRandom"`
	MsgBody         []MsgBody `json:"MsgBody"`
	MsgSeq          uint32    `json:"MsgSeq,omitempty"`
	MsgTimeStamp    int64     `json:"MsgTimeStamp,omitempty"`
	CloudCustomData string    `json:"CloudCustomData,omitempty"`
	OnlineOnlyFlag  int       `json:"OnlineOnlyFlag,omitempty"`
}

type SendGroupMessageResponse struct {
	BaseResponse
	MsgSeq  uint32 `json:"MsgSeq"`
	MsgTime int64  `json:"MsgTime"`
	MsgKey  string `json:"MsgKey"`
}

type RecallGroupMessageRequest struct {
	GroupID    string   `json:"GroupId"`
	MsgSeqList []uint32 `json:"MsgSeqList"`
}

type RecallGroupMessageResponse struct {
	BaseResponse
	RecallMsgList []RecallResultItem `json:"RecallMsgList"`
}

type RecallResultItem struct {
	MsgSeq     uint32 `json:"MsgSeq"`
	ResultCode int    `json:"ResultCode"`
}

type ChangeGroupOwnerRequest struct {
	GroupID          string `json:"GroupId"`
	NewOwner_Account string `json:"NewOwner_Account"`
}

type ChangeGroupOwnerResponse struct {
	BaseResponse
}

type ImportGroupRequest struct {
	Owner_Account   string `json:"Owner_Account"`
	Type            string `json:"Type,omitempty"`
	GroupID         string `json:"GroupId,omitempty"`
	Name            string `json:"Name,omitempty"`
	Introduction    string `json:"Introduction,omitempty"`
	Notification    string `json:"Notification,omitempty"`
	FaceURL         string `json:"FaceUrl,omitempty"`
	MaxMemberCount  int    `json:"MaxMemberCount,omitempty"`
	CreateTime      int64  `json:"CreateTime,omitempty"`
	ShutUpAllMember string `json:"ShutUpAllMember,omitempty"`
	ApplyJoinOption string `json:"ApplyJoinOption,omitempty"`
}

type ImportGroupResponse struct {
	BaseResponse
	GroupID string `json:"GroupId"`
}

type ImportGroupMemberRequest struct {
	GroupID    string       `json:"GroupId"`
	MemberList []MemberItem `json:"MemberList"`
}

type ImportGroupMemberResponse struct {
	BaseResponse
	MemberList []MemberResultItem `json:"MemberList"`
}

type ImportGroupMessageRequest struct {
	GroupID        string    `json:"GroupId"`
	Sender_Account string    `json:"Sender_Account"`
	MsgRandom      uint32    `json:"MsgRandom"`
	MsgSeq         uint32    `json:"MsgSeq"`
	MsgTimeStamp   int64     `json:"MsgTimeStamp"`
	MsgBody        []MsgBody `json:"MsgBody"`
}

type ImportGroupMessageResponse struct {
	BaseResponse
	MsgSeq uint32 `json:"MsgSeq"`
}

type SetUnreadMsgNumRequest struct {
	GroupID      string `json:"GroupId"`
	UserID       string `json:"UserID"`
	UnreadMsgNum int    `json:"UnreadMsgNum"`
}

type SetUnreadMsgNumResponse struct {
	BaseResponse
}

type DeleteGroupMsgBySenderRequest struct {
	GroupID        string `json:"GroupId"`
	Sender_Account string `json:"Sender_Account"`
}

type DeleteGroupMsgBySenderResponse struct {
	BaseResponse
}

type GetGroupHistoryMessagesRequest struct {
	GroupID       string `json:"GroupId"`
	ReqMsgNumber  int    `json:"ReqMsgNumber"`
	AnchorMsgTime int64  `json:"AnchorMsgTime,omitempty"`
	AnchorMsgSeq  uint32 `json:"AnchorMsgSeq,omitempty"`
}

type GetGroupHistoryMessagesResponse struct {
	BaseResponse
	Complete    int            `json:"Complete"`
	LastMsgTime int64          `json:"LastMsgTime"`
	MsgList     []GroupMsgItem `json:"MsgList"`
}

type GroupMsgItem struct {
	MsgSeq          uint32    `json:"MsgSeq"`
	MsgRandom       uint32    `json:"MsgRandom"`
	MsgTimeStamp    int64     `json:"MsgTimeStamp"`
	Sender_Account  string    `json:"Sender_Account"`
	Body            []MsgBody `json:"MsgBody"`
	CloudCustomData string    `json:"CloudCustomData,omitempty"`
}

type GetOnlineMemberCountRequest struct {
	GroupID string `json:"GroupId"`
}

type GetOnlineMemberCountResponse struct {
	BaseResponse
	OnlineMemberNum int `json:"OnlineMemberNum"`
}
