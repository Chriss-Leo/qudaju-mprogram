package controller

import (
	"crypto/sha1"
	"crypto/subtle"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/service"
	"github.com/gin-gonic/gin"
)

func imageFailure(c *gin.Context, err error) bool {
	switch err {
	case service.ErrImageRisk, service.ErrImagePending, service.ErrImageUnavailable:
		c.AbortWithStatusJSON(200, gin.H{"code": err.Error(), "msg": err.Error()})
		return true
	}
	return false
}

func (r *ReviewEndpoint) Preview(c *gin.Context) {
	path, ok := r.Images.Preview(c.Request.Context(), c.Param("ticket"))
	if !ok {
		c.Status(404)
		return
	}
	c.Header("Content-Type", "image/jpeg")
	c.File(path)
}

type ReviewEndpoint struct{ Images *service.ImageReview }
type imageEvent struct {
	Event   string
	MsgType string
	Trace   string `json:"trace_id" xml:"trace_id"`
	Code    *int   `json:"errcode" xml:"errcode"`
	Result  struct {
		Suggest string `json:"suggest" xml:"suggest"`
	} `json:"result" xml:"result"`
}

// WeChat plaintext message-server verification over HTTPS.
func (r *ReviewEndpoint) Callback(c *gin.Context) {
	stamp, nonce := c.Query("timestamp"), c.Query("nonce")
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	parts := []string{r.Images.Token, stamp, nonce}
	sort.Strings(parts)
	signature := fmt.Sprintf("%x", sha1.Sum([]byte(strings.Join(parts, ""))))
	if r.Images.Token == "" || nonce == "" || err != nil || time.Since(time.Unix(seconds, 0)).Abs() > 5*time.Minute || subtle.ConstantTimeCompare([]byte(signature), []byte(c.Query("signature"))) != 1 {
		c.Status(http.StatusForbidden)
		return
	}
	if c.Request.Method == http.MethodGet {
		c.String(200, "%s", c.Query("echostr"))
		return
	}
	var event imageEvent
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil || len(raw) == 0 {
		c.Status(400)
		return
	}
	if strings.HasPrefix(strings.TrimSpace(string(raw)), "<") {
		err = xml.Unmarshal(raw, &event)
	} else {
		err = json.Unmarshal(raw, &event)
	}
	if err != nil {
		c.Status(400)
		return
	}
	if event.Event == "wxa_media_check" {
		decision := event.Result.Suggest
		if event.Code == nil || *event.Code != 0 {
			decision = "failed"
		}
		if r.Images.Complete(c.Request.Context(), event.Trace, decision) != nil {
			c.Status(503)
			return
		}
	}
	c.String(200, "success")
}
