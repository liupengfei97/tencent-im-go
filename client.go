package im

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/liupengfei97/tencent-im-go/account"
	"github.com/liupengfei97/tencent-im-go/group"
	"github.com/liupengfei97/tencent-im-go/message"
	"github.com/liupengfei97/tencent-im-go/mute"
	"github.com/liupengfei97/tencent-im-go/profile"
	"github.com/liupengfei97/tencent-im-go/sns"
	"github.com/liupengfei97/tencent-im-go/userSig"
)

type Client struct {
	config     *Config
	httpClient *http.Client
	userSigSvc *userSig.UserSigService
}

func New(config *Config) (*Client, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		userSigSvc: userSig.NewUserSigService(config.AppID, config.SecretKey),
	}, nil
}

func (c *Client) Config() *Config {
	return c.config
}

func (c *Client) UserSigService() *userSig.UserSigService {
	return c.userSigSvc
}

func (c *Client) Account() *account.Service {
	return account.New(c.DoRequest)
}

func (c *Client) Message() *message.Service {
	return message.New(c.DoRequest)
}

func (c *Client) Profile() *profile.Service {
	return profile.New(c.DoRequest)
}

func (c *Client) SNS() *sns.Service {
	return sns.New(c.DoRequest)
}

func (c *Client) Group() *group.Service {
	return group.New(c.DoRequest)
}

func (c *Client) Mute() *mute.Service {
	return mute.New(c.DoRequest)
}

func (c *Client) DoRequest(ctx context.Context, path string, body interface{}, resp interface{}) error {
	userSign, err := c.userSigSvc.GenUserSig(c.config.AdminID, c.config.UserSigExpire)
	if err != nil {
		return fmt.Errorf("failed to generate userSig: %w", err)
	}

	url := fmt.Sprintf("https://%s%s?sdkappid=%d&identifier=%s&usersig=%s&random=%d&contenttype=json",
		c.config.GetEndpoint(),
		path,
		c.config.AppID,
		c.config.AdminID,
		userSign,
		rand.Uint32(),
	)

	var bodyBytes []byte
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
	} else {
		bodyBytes = []byte("{}")
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer response.Body.Close()

	respBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	var baseResp BaseResponse
	if err := json.Unmarshal(respBytes, &baseResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if !baseResp.IsSuccess() {
		return baseResp.ToError()
	}

	if resp != nil {
		if err := json.Unmarshal(respBytes, resp); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}
