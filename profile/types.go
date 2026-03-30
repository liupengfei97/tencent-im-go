package profile

type BaseResponse struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	RequestId    string `json:"RequestId,omitempty"`
}

type SetPortraitRequest struct {
	FromAccount string        `json:"From_Account"`
	Profiles    []ProfileItem `json:"Profiles"`
}

type ProfileItem struct {
	Nick       string `json:"Nick,omitempty"`
	FaceURL    string `json:"FaceUrl,omitempty"`
	Birthday   int    `json:"Birthday,omitempty"`
	Gender     int    `json:"Gender,omitempty"`
	Location   string `json:"Location,omitempty"`
	Signature  string `json:"Signature,omitempty"`
	AllowType  int    `json:"AddPermission,omitempty"`
	Language   string `json:"Language,omitempty"`
	AdminLevel int    `json:"AdminForverType,omitempty"`
}

type SetPortraitResponse struct {
	BaseResponse
}

type GetPortraitRequest struct {
	FromAccount string   `json:"From_Account"`
	ToAccounts  []string `json:"To_Accounts"`
	TagList     []string `json:"TagList,omitempty"`
}

type GetPortraitResponse struct {
	BaseResponse
	UserProfileItems []UserProfileItem `json:"UserProfileItem"`
}

type UserProfileItem struct {
	UserID  string        `json:"UserID"`
	Profile []ProfileItem `json:"ProfileItem"`
}
