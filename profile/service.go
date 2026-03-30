package profile

import "context"

type Service struct {
	doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error
}

func New(doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error) *Service {
	return &Service{doRequest: doRequest}
}

func (s *Service) SetPortrait(ctx context.Context, req *SetPortraitRequest) (*SetPortraitResponse, error) {
	resp := new(SetPortraitResponse)
	err := s.doRequest(ctx, "/v4/profile/portrait_set", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetPortrait(ctx context.Context, req *GetPortraitRequest) (*GetPortraitResponse, error) {
	resp := new(GetPortraitResponse)
	err := s.doRequest(ctx, "/v4/profile/portrait_get", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
