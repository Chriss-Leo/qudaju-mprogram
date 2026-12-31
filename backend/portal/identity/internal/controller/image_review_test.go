package controller

import (
	"crypto/sha1"
	"fmt"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/service"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReviewEndpoint(t *testing.T) {
	router := gin.New()
	review := ReviewEndpoint{Images: &service.ImageReview{Token: "aaa"}}
	router.GET("/callback", review.Callback)
	router.POST("/callback", review.Callback)
	stamp := fmt.Sprint(time.Now().Unix())
	signature := fmt.Sprintf("%x", sha1.Sum([]byte(stamp+"aaa"+"zzz")))
	url := "/callback?timestamp=" + stamp + "&nonce=zzz&echostr=ok&signature=" + signature
	for _, tc := range []struct {
		method, path, body string
		status             int
		response           string
	}{
		{"GET", url, "", 200, "ok"},
		{"POST", url + "bad", "{}", 403, ""},
		{"POST", url, "invalid", 400, ""},
		{"POST", url, `{"Event":"other"}`, 200, "success"},
		{"POST", url, `{"Event":"wxa_media_check","errcode":0,"result":{"suggest":"pass"}}`, 503, ""},
		{"POST", url, `<xml><Event>wxa_media_check</Event><errcode>0</errcode></xml>`, 503, ""},
	} {
		out := httptest.NewRecorder()
		router.ServeHTTP(out, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if out.Code != tc.status || out.Body.String() != tc.response {
			t.Fatal(tc.method, out.Code, out.Body.String())
		}
	}
}
