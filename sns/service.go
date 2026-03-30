package sns

import "context"

type Service struct {
	doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error
}

func New(doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error) *Service {
	return &Service{doRequest: doRequest}
}

// 好友管理
func (s *Service) AddFriend(ctx context.Context, req *AddFriendRequest) (*AddFriendResponse, error) {
	resp := new(AddFriendResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_add", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ImportFriend(ctx context.Context, req *ImportFriendRequest) (*ImportFriendResponse, error) {
	resp := new(ImportFriendResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_import", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) UpdateFriend(ctx context.Context, req *UpdateFriendRequest) (*UpdateFriendResponse, error) {
	resp := new(UpdateFriendResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_update", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) DeleteFriend(ctx context.Context, req *DeleteFriendRequest) (*DeleteFriendResponse, error) {
	resp := new(DeleteFriendResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_delete", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) DeleteAllFriends(ctx context.Context, req *DeleteAllFriendsRequest) (*DeleteAllFriendsResponse, error) {
	resp := new(DeleteAllFriendsResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_delete_all", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) CheckFriends(ctx context.Context, req *CheckFriendsRequest) (*CheckFriendsResponse, error) {
	resp := new(CheckFriendsResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_check", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetFriends(ctx context.Context, req *GetFriendsRequest) (*GetFriendsResponse, error) {
	resp := new(GetFriendsResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_get", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetFriendList(ctx context.Context, req *GetFriendListRequest) (*GetFriendListResponse, error) {
	resp := new(GetFriendListResponse)
	err := s.doRequest(ctx, "/v4/sns/friend_get_list", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 黑名单管理
func (s *Service) AddBlackList(ctx context.Context, req *AddBlackListRequest) (*AddBlackListResponse, error) {
	resp := new(AddBlackListResponse)
	err := s.doRequest(ctx, "/v4/sns/black_list_add", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) DeleteBlackList(ctx context.Context, req *DeleteBlackListRequest) (*DeleteBlackListResponse, error) {
	resp := new(DeleteBlackListResponse)
	err := s.doRequest(ctx, "/v4/sns/black_list_delete", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetBlackList(ctx context.Context, req *GetBlackListRequest) (*GetBlackListResponse, error) {
	resp := new(GetBlackListResponse)
	err := s.doRequest(ctx, "/v4/sns/black_list_get", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) CheckBlackList(ctx context.Context, req *CheckBlackListRequest) (*CheckBlackListResponse, error) {
	resp := new(CheckBlackListResponse)
	err := s.doRequest(ctx, "/v4/sns/black_list_check", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 分组管理
func (s *Service) AddFriendGroup(ctx context.Context, req *AddFriendGroupRequest) (*AddFriendGroupResponse, error) {
	resp := new(AddFriendGroupResponse)
	err := s.doRequest(ctx, "/v4/sns/group_add", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) DeleteFriendGroup(ctx context.Context, req *DeleteFriendGroupRequest) (*DeleteFriendGroupResponse, error) {
	resp := new(DeleteFriendGroupResponse)
	err := s.doRequest(ctx, "/v4/sns/group_delete", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetFriendGroup(ctx context.Context, req *GetFriendGroupRequest) (*GetFriendGroupResponse, error) {
	resp := new(GetFriendGroupResponse)
	err := s.doRequest(ctx, "/v4/sns/group_get", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
