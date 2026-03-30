package account

import "context"

type Service struct {
	doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error
}

func New(doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error) *Service {
	return &Service{doRequest: doRequest}
}

func (s *Service) Import(ctx context.Context, req *ImportRequest) (*ImportResponse, error) {
	resp := new(ImportResponse)
	err := s.doRequest(ctx, "/v4/im_open_login_svc/account_import", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) MultiImport(ctx context.Context, req *MultiImportRequest) (*MultiImportResponse, error) {
	resp := new(MultiImportResponse)
	err := s.doRequest(ctx, "/v4/im_open_login_svc/multiaccount_import", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) Delete(ctx context.Context, req *DeleteRequest) (*DeleteResponse, error) {
	resp := new(DeleteResponse)
	err := s.doRequest(ctx, "/v4/im_open_login_svc/account_delete", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) Check(ctx context.Context, req *CheckRequest) (*CheckResponse, error) {
	resp := new(CheckResponse)
	err := s.doRequest(ctx, "/v4/im_open_login_svc/account_check", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) Kick(ctx context.Context, req *KickRequest) (*KickResponse, error) {
	resp := new(KickResponse)
	err := s.doRequest(ctx, "/v4/im_open_login_svc/kick", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) QueryOnlineStatus(ctx context.Context, req *QueryOnlineStatusRequest) (*QueryOnlineStatusResponse, error) {
	resp := new(QueryOnlineStatusResponse)
	err := s.doRequest(ctx, "/v4/openim/query_online_status", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
