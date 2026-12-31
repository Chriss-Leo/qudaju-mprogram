package rpc

import "context"

type SubscribeMessage struct {
	To       string                       `json:"touser"`
	Template string                       `json:"template_id"`
	Page     string                       `json:"page"`
	State    string                       `json:"miniprogram_state"`
	Data     map[string]map[string]string `json:"data"`
}

// A transport failure after POST has an unknown outcome. Never replay it blindly.
const (
	TokenUnavailable = -10001
	DeliveryUnknown  = -10002
)

func (c *WeChatClient) SendSubscription(ctx context.Context, msg SubscribeMessage) int {
	return c.sendSubscription(ctx, msg, "https://api.weixin.qq.com/cgi-bin/message/subscribe/send")
}
func (c *WeChatClient) sendSubscription(ctx context.Context, msg SubscribeMessage, endpoint string) int {
	rejected := ""
	for {
		token, err := c.serverToken(ctx, rejected)
		if err != nil {
			return TokenUnavailable
		}
		var result struct {
			Code *int `json:"errcode"`
		}
		res, err := c.HTTP.R().SetContext(ctx).SetQueryParam("access_token", token).SetBody(msg).SetForceResponseContentType("application/json").SetResult(&result).Post(endpoint)
		if err != nil || res == nil || res.StatusCode() != 200 || result.Code == nil {
			return DeliveryUnknown
		}
		code := *result.Code
		if rejected == "" && (code == 40001 || code == 40014 || code == 42001) {
			rejected = token
			continue
		}
		return code
	}
}
