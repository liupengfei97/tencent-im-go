package message

import "context"

type Service struct {
	doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error
}

func New(doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error) *Service {
	return &Service{doRequest: doRequest}
}

func (s *Service) SendC2C(ctx context.Context, req *SendC2CRequest) (*SendC2CResponse, error) {
	resp := new(SendC2CResponse)
	err := s.doRequest(ctx, "/v4/openim/sendmsg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) BatchSendC2C(ctx context.Context, req *BatchSendC2CRequest) (*BatchSendC2CResponse, error) {
	resp := new(BatchSendC2CResponse)
	err := s.doRequest(ctx, "/v4/openim/batchsendmsg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ImportC2C(ctx context.Context, req *ImportC2CRequest) (*ImportC2CResponse, error) {
	resp := new(ImportC2CResponse)
	err := s.doRequest(ctx, "/v4/openim/importmsg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetRoamingMessages(ctx context.Context, req *GetRoamingMessagesRequest) (*GetRoamingMessagesResponse, error) {
	resp := new(GetRoamingMessagesResponse)
	err := s.doRequest(ctx, "/v4/openim/admin_getroammsg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) WithdrawC2C(ctx context.Context, req *WithdrawC2CRequest) (*WithdrawC2CResponse, error) {
	resp := new(WithdrawC2CResponse)
	err := s.doRequest(ctx, "/v4/openim/admin_msgwithdraw", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) SetMessageRead(ctx context.Context, req *SetMessageReadRequest) (*SetMessageReadResponse, error) {
	resp := new(SetMessageReadResponse)
	err := s.doRequest(ctx, "/v4/openim/admin_set_msg_read", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) ModifyC2C(ctx context.Context, req *ModifyC2CRequest) (*ModifyC2CResponse, error) {
	resp := new(ModifyC2CResponse)
	err := s.doRequest(ctx, "/v4/openim/modify_c2c_msg", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
