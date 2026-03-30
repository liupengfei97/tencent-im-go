package group

import "context"

type Service struct {
	doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error
}

func New(doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error) *Service {
	return &Service{doRequest: doRequest}
}

func (s *Service) CreateGroup(ctx context.Context, req *CreateGroupRequest) (*CreateGroupResponse, error) {
	resp := new(CreateGroupResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/create_group", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetGroupList(ctx context.Context, req *GetGroupListRequest) (*GetGroupListResponse, error) {
	resp := new(GetGroupListResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/get_appid_group_list", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetGroupInfo(ctx context.Context, req *GetGroupInfoRequest) (*GetGroupInfoResponse, error) {
	resp := new(GetGroupInfoResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/get_group_info", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetGroupMemberInfo(ctx context.Context, req *GetGroupMemberInfoRequest) (*GetGroupMemberInfoResponse, error) {
	resp := new(GetGroupMemberInfoResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/get_group_member_info", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ModifyGroupBaseInfo(ctx context.Context, req *ModifyGroupBaseInfoRequest) (*ModifyGroupBaseInfoResponse, error) {
	resp := new(ModifyGroupBaseInfoResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/modify_group_base_info", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) AddGroupMember(ctx context.Context, req *AddGroupMemberRequest) (*AddGroupMemberResponse, error) {
	resp := new(AddGroupMemberResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/add_group_member", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) DeleteGroupMember(ctx context.Context, req *DeleteGroupMemberRequest) (*DeleteGroupMemberResponse, error) {
	resp := new(DeleteGroupMemberResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/delete_group_member", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ModifyGroupMemberInfo(ctx context.Context, req *ModifyGroupMemberInfoRequest) (*ModifyGroupMemberInfoResponse, error) {
	resp := new(ModifyGroupMemberInfoResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/modify_group_member_info", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) DestroyGroup(ctx context.Context, req *DestroyGroupRequest) (*DestroyGroupResponse, error) {
	resp := new(DestroyGroupResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/destroy_group", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetJoinedGroupList(ctx context.Context, req *GetJoinedGroupListRequest) (*GetJoinedGroupListResponse, error) {
	resp := new(GetJoinedGroupListResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/get_joined_group_list", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetRoleInGroup(ctx context.Context, req *GetRoleInGroupRequest) (*GetRoleInGroupResponse, error) {
	resp := new(GetRoleInGroupResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/get_role_in_group", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ForbidSendMsg(ctx context.Context, req *ForbidSendMsgRequest) (*ForbidSendMsgResponse, error) {
	resp := new(ForbidSendMsgResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/forbid_send_msg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetGroupMutedAccount(ctx context.Context, req *GetGroupMutedAccountRequest) (*GetGroupMutedAccountResponse, error) {
	resp := new(GetGroupMutedAccountResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/get_group_muted_account", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) SendGroupMessage(ctx context.Context, req *SendGroupMessageRequest) (*SendGroupMessageResponse, error) {
	resp := new(SendGroupMessageResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/send_group_msg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) RecallGroupMessage(ctx context.Context, req *RecallGroupMessageRequest) (*RecallGroupMessageResponse, error) {
	resp := new(RecallGroupMessageResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/group_msg_recall", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ChangeGroupOwner(ctx context.Context, req *ChangeGroupOwnerRequest) (*ChangeGroupOwnerResponse, error) {
	resp := new(ChangeGroupOwnerResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/change_group_owner", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ImportGroup(ctx context.Context, req *ImportGroupRequest) (*ImportGroupResponse, error) {
	resp := new(ImportGroupResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/import_group", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ImportGroupMember(ctx context.Context, req *ImportGroupMemberRequest) (*ImportGroupMemberResponse, error) {
	resp := new(ImportGroupMemberResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/import_group_member", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ImportGroupMessage(ctx context.Context, req *ImportGroupMessageRequest) (*ImportGroupMessageResponse, error) {
	resp := new(ImportGroupMessageResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/import_group_msg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) SetUnreadMsgNum(ctx context.Context, req *SetUnreadMsgNumRequest) (*SetUnreadMsgNumResponse, error) {
	resp := new(SetUnreadMsgNumResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/set_unread_msg_num", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) DeleteGroupMsgBySender(ctx context.Context, req *DeleteGroupMsgBySenderRequest) (*DeleteGroupMsgBySenderResponse, error) {
	resp := new(DeleteGroupMsgBySenderResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/delete_group_msg_by_sender", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetGroupHistoryMessages(ctx context.Context, req *GetGroupHistoryMessagesRequest) (*GetGroupHistoryMessagesResponse, error) {
	resp := new(GetGroupHistoryMessagesResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/group_msg_get_simple", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetOnlineMemberCount(ctx context.Context, req *GetOnlineMemberCountRequest) (*GetOnlineMemberCountResponse, error) {
	resp := new(GetOnlineMemberCountResponse)
	err := s.doRequest(ctx, "/v4/group_open_http_svc/get_online_member_num", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
