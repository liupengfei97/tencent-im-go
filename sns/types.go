package sns

type BaseResponse struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	RequestId    string `json:"RequestId,omitempty"`
}

// 好友管理
type AddFriendRequest struct {
	FromAccount string       `json:"From_Account"`
	Friends     []FriendItem `json:"Friends"`
	AddType     int          `json:"AddType,omitempty"`
	ForceAdd    int          `json:"ForceAdd,omitempty"`
}

type FriendItem struct {
	ToAccount  string `json:"To_Account"`
	Remark     string `json:"Remark,omitempty"`
	GroupName  string `json:"GroupName,omitempty"`
	AddSource  string `json:"AddSource,omitempty"`
	StarFriend int    `json:"StarFriend,omitempty"`
}

type AddFriendResponse struct {
	BaseResponse
	ResultItems []FriendResultItem `json:"ResultItem"`
}

type FriendResultItem struct {
	ToAccount  string `json:"To_Account"`
	ResultCode int    `json:"ResultCode"`
	ResultInfo string `json:"ResultInfo,omitempty"`
}

type ImportFriendRequest struct {
	FromAccount string       `json:"From_Account"`
	Friends     []FriendItem `json:"Friends"`
}

type ImportFriendResponse struct {
	BaseResponse
}

type UpdateFriendRequest struct {
	FromAccount string       `json:"From_Account"`
	UpdateItem  []UpdateItem `json:"UpdateItem"`
}

type UpdateItem struct {
	ToAccount  string `json:"To_Account"`
	Remark     string `json:"Remark,omitempty"`
	GroupName  string `json:"GroupName,omitempty"`
	StarFriend int    `json:"StarFriend,omitempty"`
	AddSource  string `json:"AddSource,omitempty"`
}

type UpdateFriendResponse struct {
	BaseResponse
	ResultItems []FriendResultItem `json:"ResultItem"`
}

type DeleteFriendRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts"`
	DeleteType  int      `json:"DeleteType,omitempty"`
}

type DeleteFriendResponse struct {
	BaseResponse
	ResultItems []FriendResultItem `json:"ResultItem"`
}

type DeleteAllFriendsRequest struct {
	FromAccount string `json:"From_Account"`
}

type DeleteAllFriendsResponse struct {
	BaseResponse
}

type CheckFriendsRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts"`
	CheckType   int      `json:"CheckType"`
}

type CheckFriendsResponse struct {
	BaseResponse
	ResultItems []CheckResultItem `json:"ResultItem"`
}

type CheckResultItem struct {
	ToAccount  string `json:"To_Account"`
	ResultCode int    `json:"ResultCode"`
	Relation   string `json:"Relation"`
}

type GetFriendsRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts,omitempty"`
	TagList     []string `json:"TagList,omitempty"`
	StartIndex  int      `json:"StartIndex"`
	LimitedNum  int      `json:"LimitedNum,omitempty"`
}

type GetFriendsResponse struct {
	BaseResponse
	FriendNumber int          `json:"FriendNumber"`
	FriendList   []FriendInfo `json:"FriendList"`
	StartIndex   int          `json:"StartIndex"`
	CompleteFlag int          `json:"CompleteFlag"`
}

type FriendInfo struct {
	ToAccount   string        `json:"To_Account"`
	Remark      string        `json:"Remark,omitempty"`
	GroupName   []string      `json:"GroupName,omitempty"`
	AddTime     int64         `json:"AddTime"`
	AddSource   string        `json:"AddSource"`
	StarFriend  int           `json:"StarFriend"`
	ProfileItem []ProfileItem `json:"ProfileItem"`
}

type ProfileItem struct {
	Tag   string `json:"Tag"`
	Value string `json:"Value"`
}

type GetFriendListRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts"`
	TagList     []string `json:"TagList,omitempty"`
}

type GetFriendListResponse struct {
	BaseResponse
	FriendList []FriendInfo `json:"FriendItem"`
}

// 黑名单管理
type AddBlackListRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts"`
}

type AddBlackListResponse struct {
	BaseResponse
	ResultItems []BlackListResultItem `json:"ResultItem"`
}

type BlackListResultItem struct {
	ToAccount  string `json:"To_Account"`
	ResultCode int    `json:"ResultCode"`
}

type DeleteBlackListRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts"`
}

type DeleteBlackListResponse struct {
	BaseResponse
	ResultItems []BlackListResultItem `json:"ResultItem"`
}

type GetBlackListRequest struct {
	FromAccount   string `json:"From_Account"`
	StartIndex    int    `json:"StartIndex"`
	MaxLimitedNum int    `json:"MaxLimitedNum,omitempty"`
}

type GetBlackListResponse struct {
	BaseResponse
	BlackList    []BlackListItem `json:"BlackListItem"`
	StartIndex   int             `json:"StartIndex"`
	TotalCount   int             `json:"TotalCount"`
	CompleteFlag int             `json:"CompleteFlag"`
}

type BlackListItem struct {
	ToAccount string `json:"To_Account"`
	AddTime   int64  `json:"AddTime"`
}

type CheckBlackListRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts"`
	CheckType   int      `json:"CheckType"`
}

type CheckBlackListResponse struct {
	BaseResponse
	ResultItems []CheckBlackResultItem `json:"ResultItem"`
}

type CheckBlackResultItem struct {
	ToAccount  string `json:"To_Account"`
	ResultCode int    `json:"ResultCode"`
	Relation   string `json:"Relation"`
}

// 分组管理
type AddFriendGroupRequest struct {
	FromAccount string   `json:"From_Account"`
	GroupNames  []string `json:"GroupNames"`
	ToAccounts  []string `json:"To_Accounts,omitempty"`
}

type AddFriendGroupResponse struct {
	BaseResponse
	ResultItems []FriendGroupResultItem `json:"ResultItem"`
}

type FriendGroupResultItem struct {
	GroupName  string `json:"GroupName"`
	ResultCode int    `json:"ResultCode"`
}

type DeleteFriendGroupRequest struct {
	FromAccount string   `json:"From_Account"`
	GroupNames  []string `json:"GroupNames"`
}

type DeleteFriendGroupResponse struct {
	BaseResponse
}

type GetFriendGroupRequest struct {
	FromAccount string   `json:"From_Account"`
	GroupNames  []string `json:"GroupNames,omitempty"`
}

type GetFriendGroupResponse struct {
	BaseResponse
	FriendGroupList []FriendGroupInfo `json:"FriendGroupItem"`
}

type FriendGroupInfo struct {
	GroupName     string   `json:"GroupName"`
	MemberCount   int      `json:"MemberCount"`
	MemberUinList []string `json:"Member_Account"`
}
