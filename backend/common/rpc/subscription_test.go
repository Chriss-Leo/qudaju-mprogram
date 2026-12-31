package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSubscription(t *testing.T) {
	calls, tokens := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			tokens++
			fmt.Fprintf(w, `{"access_token":"test%d","expires_in":7200}`, tokens)
			return
		}
		var msg SubscribeMessage
		if r.Method != "POST" || r.URL.Query().Get("access_token") != fmt.Sprintf("test%d", tokens) || json.NewDecoder(r.Body).Decode(&msg) != nil || msg.Template != "template" || msg.To != "recipient" {
			t.Error("wrong request")
		}
		calls++
		fmt.Fprint(w, []string{"", `{"errcode":42001}`, `{"errcode":0}`, `{"errcode":43101}`, `{}`}[calls])
	}))
	defer srv.Close()
	c := NewWeChatClient("test", "secret")
	c.tokenEndpoint = srv.URL + "/token"
	for _, want := range []int{0, 43101, DeliveryUnknown} {
		if got := c.sendSubscription(context.Background(), SubscribeMessage{To: "recipient", Template: "template"}, srv.URL+"/send"); got != want {
			t.Fatalf("%d != %d", got, want)
		}
	}
	if tokens != 2 || calls != 4 {
		t.Fatal(tokens, calls)
	}
}
