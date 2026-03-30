package mute

import "context"

type Service struct {
	doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error
}

func New(doRequest func(ctx context.Context, path string, body interface{}, resp interface{}) error) *Service {
	return &Service{doRequest: doRequest}
}

func (s *Service) SetNoSpeaking(ctx context.Context, req *SetNoSpeakingRequest) (*SetNoSpeakingResponse, error) {
	resp := new(SetNoSpeakingResponse)
	err := s.doRequest(ctx, "/v4/openconfigsvr/setnospeaking", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) GetNoSpeaking(ctx context.Context, req *GetNoSpeakingRequest) (*GetNoSpeakingResponse, error) {
	resp := new(GetNoSpeakingResponse)
	err := s.doRequest(ctx, "/v4/openconfigsvr/getnospeaking", req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
