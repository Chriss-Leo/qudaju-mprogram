package rpc

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type checkTransport func(*http.Request) (*http.Response, error)

func (f checkTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTextDecisions(t *testing.T) {
	c := NewWeChatClient("test", "test")
	c.tokenExpires = time.Now().Add(time.Hour)
	c.accessToken = "mock"
	for body, want := range map[string]string{
		`{"errcode":0,"result":{"suggest":"pass"}}`:   "pass",
		`{"errcode":0,"result":{"suggest":"review"}}`: "review",
		`{"errcode":87014}`:                           "risky",
		`{"errcode":48001}`:                           "unavailable",
		`{}`:                                          "unavailable",
	} {
		c.HTTP.SetTransport(checkTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/wxa/msg_sec_check" || r.Method != "POST" {
				t.Error("unexpected endpoint")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
		}))
		if got := c.CheckText(context.Background(), "mock-user", 4, "活动"); got != want {
			t.Fatalf("got %s want %s", got, want)
		}
	}
}
