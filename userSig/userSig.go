package userSig

import (
	"github.com/tencentyun/tls-sig-api-v2-golang/tencentyun"
	"strconv"
)

type UserSigService struct {
	appID     int64
	secretKey string
}

func NewUserSigService(appID int64, secretKey string) *UserSigService {
	return &UserSigService{
		appID:     appID,
		secretKey: secretKey,
	}
}

func (s *UserSigService) GenUserSig(userID string, expire uint32) (string, error) {
	appId, _ := strconv.Atoi(userID)
	sig, err := tencentyun.GenUserSig(appId, s.secretKey, userID, int(expire))
	if err != nil {
		return "", err
	}
	return sig, nil
}
