package im

import "time"

type Region string

const (
	RegionChina     Region = "china"
	RegionSingapore Region = "singapore"
	RegionSeoul     Region = "seoul"
	RegionTokyo     Region = "tokyo"
	RegionFrankfurt Region = "frankfurt"
	RegionSilicon   Region = "silicon"
	RegionJakarta   Region = "jakarta"
)

var regionEndpoints = map[Region]string{
	RegionChina:     "console.tim.qq.com",
	RegionSingapore: "adminapisgp.im.qcloud.com",
	RegionSeoul:     "adminapikr.im.qcloud.com",
	RegionTokyo:     "adminapijpn.im.qcloud.com",
	RegionFrankfurt: "adminapiger.im.qcloud.com",
	RegionSilicon:   "adminapiusa.im.qcloud.com",
	RegionJakarta:   "adminapiidn.im.qcloud.com",
}

type Config struct {
	AppID         int64
	AdminID       string
	SecretKey     string
	Region        Region
	Timeout       time.Duration
	UserSigExpire uint32
}

func NewConfig(appID int64, adminID, secretKey string, region Region) *Config {
	return &Config{
		AppID:         appID,
		AdminID:       adminID,
		SecretKey:     secretKey,
		Region:        region,
		Timeout:       30 * time.Second,
		UserSigExpire: 86400 * 180,
	}
}

func (c *Config) Validate() error {
	if c.AppID == 0 {
		return ErrInvalidConfig
	}
	if c.AdminID == "" {
		return ErrInvalidConfig
	}
	if c.SecretKey == "" {
		return ErrInvalidConfig
	}
	if endpoint, ok := regionEndpoints[c.Region]; !ok || endpoint == "" {
		return ErrInvalidConfig
	}
	return nil
}

func (c *Config) GetEndpoint() string {
	if endpoint, ok := regionEndpoints[c.Region]; ok {
		return endpoint
	}
	return "console.tim.qq.com"
}
