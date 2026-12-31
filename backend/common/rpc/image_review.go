package rpc

import "context"

func (c *WeChatClient) SubmitImage(ctx context.Context, openID string, scene int, url string) (string, int) {
	rejected := ""
	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.serverToken(ctx, rejected)
		if err != nil {
			return "", -1
		}
		var result struct {
			Code  *int   `json:"errcode"`
			Trace string `json:"trace_id"`
		}
		response, err := c.HTTP.R().SetContext(ctx).SetQueryParam("access_token", token).SetBody(map[string]any{"openid": openID, "scene": scene, "version": 2, "media_type": 2, "media_url": url}).SetForceResponseContentType("application/json").SetResult(&result).Post("https://api.weixin.qq.com/wxa/media_check_async")
		if err != nil || response == nil || response.StatusCode() != 200 || result.Code == nil {
			return "", -1
		}
		switch *result.Code {
		case 40001, 40014, 42001:
			rejected = token
		case 0:
			if result.Trace != "" {
				return result.Trace, 0
			}
			return "", -1
		default:
			return "", *result.Code
		}
	}
	return "", -1
}
