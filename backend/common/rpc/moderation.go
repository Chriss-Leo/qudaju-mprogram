package rpc

import "context"

// CheckText returns only the platform decision. Never propagate request URLs or user text.
func (c *WeChatClient) CheckText(ctx context.Context, openID string, scene int, content string) string {
	rejected := ""
	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.serverToken(ctx, rejected)
		if err != nil {
			return "unavailable"
		}
		var data struct {
			Code   *int `json:"errcode"`
			Result struct {
				Suggest string `json:"suggest"`
			} `json:"result"`
		}
		res, err := c.HTTP.R().SetContext(ctx).SetQueryParam("access_token", token).SetBody(map[string]any{"openid": openID, "scene": scene, "version": 2, "content": content}).SetForceResponseContentType("application/json").SetResult(&data).Post("https://api.weixin.qq.com/wxa/msg_sec_check")
		if err != nil || res == nil || res.StatusCode() != 200 || data.Code == nil {
			return "unavailable"
		}
		switch *data.Code {
		case 40001, 40014, 42001:
			rejected = token
		case 87014:
			return "risky"
		case 0:
			return data.Result.Suggest
		default:
			return "unavailable"
		}
	}
	return "unavailable"
}
