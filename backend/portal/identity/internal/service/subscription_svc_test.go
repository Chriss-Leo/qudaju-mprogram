package service

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Chriss-Leo/jushe-mprogram/backend/common/db"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/rpc"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
)

type recordingWechat struct {
	code     int
	messages []rpc.SubscribeMessage
}

func (w *recordingWechat) SendSubscription(_ context.Context, m rpc.SubscribeMessage) int {
	w.messages = append(w.messages, m)
	return w.code
}

func TestSubscriptionConfig(t *testing.T) {
	for _, raw := range []string{`{}`, `{"state":"trial","templates":{"review":{"id":"longtemplate","fields":{"thing1":"meeting"}}}}`, `{"state":"trial","templates":{"unknown":{"id":"longtemplate","fields":{"thing1":"title"}}}}`} {
		if _, err := ParseSubscriptions(raw); err == nil {
			t.Fatal(raw)
		}
	}
	conf, err := ParseSubscriptions(`{"state":"trial","templates":{"review":{"id":"longtemplate","fields":{"thing1":"title","phrase2":"status"}}}}`)
	if err != nil {
		t.Fatal(err)
	}
	m := buildMessage(repository.Delivery{Title: strings.Repeat("趣", 25), Topic: "review", EventValue: "rejected"}, conf.Templates["review"], conf.State)
	if m.State != "trial" || m.Data["phrase2"]["value"] != "未通过" || len([]rune(m.Data["thing1"]["value"])) != 20 {
		t.Fatal(m)
	}
}
func TestSubscriptionDB(t *testing.T) {
	dsn := os.Getenv("MEETUP_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated DB required")
	}
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	denied := func(err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected refusal")
		}
	}
	g, err := db.Open(dsn)
	ok(err)
	var name string
	ok(g.Raw("SELECT current_database()").Scan(&name).Error)
	if !strings.HasPrefix(name, "jushe_test_") {
		t.Fatal("isolated DB required")
	}
	ctx := context.Background()
	user := func(open string) int64 {
		var id int64
		ok(g.Raw("INSERT INTO public.auth_user(wechat_app_id,wechat_open_id) VALUES('subtest',?) RETURNING id", open).Scan(&id).Error)
		return id
	}
	hostOpen, guestOpen := randomKey(), randomKey()
	host, guest := user(hostOpen), user(guestOpen)
	wx := &recordingWechat{}
	svc := SubscriptionSvc{Repo: repository.SubscriptionRepo{DB: g}, AppID: "subtest", Sender: wx, Config: SubscriptionConfig{State: "developer", Templates: map[string]Template{}}}
	for key := range labels {
		svc.Config.Templates[key] = Template{ID: "template_" + key, Fields: map[string]string{"thing1": "title", "phrase2": "status", "time3": "start"}}
	}
	m := MeetupSvc{Subscriptions: svc.Config, Repo: repository.MeetupRepo{DB: g}}
	c := ChatSvc{Repo: repository.ChatRepo{DB: g}}
	date := func(n int) string { return time.Now().In(cn).Add(time.Duration(n) * time.Minute).Format(layout) }
	consent := func(topic string) repository.Subscription {
		return repository.Subscription{Topic: topic, TemplateID: "template_" + topic, RequestID: "request_" + topic, MeetupID: "untrusted"}
	}
	id, err := m.Save(ctx, host, "", MeetupInput{Subscriptions: []repository.Subscription{consent("application"), consent("cancel")}, Title: "桌游", Body: "活动", Category: "桌游", Tags: []string{"策略"}, Start: date(45), End: date(120), Deadline: date(30), Review: true, Capacity: 3, Meeting: "私密", Area: "公开", RequestID: randomKey()})
	ok(err)
	grant := func(uid int64, topic string) error {
		return svc.Grant(ctx, uid, repository.Subscription{Topic: topic, TemplateID: "template_" + topic, MeetupID: id, RequestID: "request_" + topic})
	}
	send := func(topic, recipient string) {
		t.Helper()
		n := len(wx.messages)
		found, e := svc.Deliver(ctx)
		ok(e)
		if !found || len(wx.messages) != n+1 {
			t.Fatal("not sent", topic)
		}
		msg := wx.messages[n]
		if msg.Template != "template_"+topic || msg.To != recipient || msg.Data["thing1"]["value"] != "桌游" {
			t.Fatal(msg)
		}
	}
	empty := func() {
		t.Helper()
		found, e := svc.Deliver(ctx)
		ok(e)
		if found {
			t.Fatal("unexpected delivery")
		}
	}
	denied(grant(guest, "application"))
	denied(grant(guest, "review"))
	hostOpts, err := svc.Options(ctx, host)
	ok(err)
	if len(hostOpts.Active) != 1 || hostOpts.Active[0].MeetupID != id || hostOpts.Active[0].Topic != "application" {
		t.Fatal(hostOpts)
	}
	ok(grant(host, "application"))
	apply := Action{Action: "apply", Revision: 2, Subscriptions: []repository.Subscription{consent("review"), consent("start"), consent("invite")}}
	denied(m.Change(ctx, guest, id, apply))
	before, err := svc.Options(ctx, guest)
	ok(err)
	if len(before.Active) != 0 {
		t.Fatal("failed application saved grants")
	}
	apply.Revision = 1
	ok(m.Change(ctx, guest, id, apply))
	after, err := svc.Options(ctx, guest)
	ok(err)
	if len(after.Active) != 2 {
		t.Fatal(after)
	}
	for _, g := range after.Active {
		if g.MeetupID != id || (g.Topic != "review" && g.Topic != "invite") {
			t.Fatal(g)
		}
	}
	send("application", hostOpen)
	empty()
	denied(grant(host, "application"))
	denied(grant(guest, "start"))
	ok(grant(guest, "invite"))
	ok(grant(guest, "review"))
	ok(grant(guest, "cancel"))
	options, err := svc.Options(ctx, guest)
	ok(err)
	if len(options.Active) != 3 {
		t.Fatal(options)
	}
	_, err = c.Invite(ctx, host, guest, id, "你好")
	ok(err)
	send("invite", guestOpen)
	ok(m.Change(ctx, host, id, Action{Action: "approve", UserID: guest}))
	wx.code = -1
	send("review", guestOpen)
	empty()
	ok(g.Exec("UPDATE public.wechat_subscription SET next_at=now() WHERE meetup_id=? AND state='queued'", id).Error)
	wx.code = 0
	send("review", guestOpen)
	ok(grant(guest, "start"))
	ok(svc.Repo.Schedule(ctx))
	ok(svc.Repo.Schedule(ctx))
	wx.code = 43101
	send("start", guestOpen)
	empty()
	wx.code = 0
	// Rejection retains only the result reminder. Withdrawal drops even queued invitations.
	first := guest
	guest = user(randomKey())
	ok(m.Change(ctx, guest, id, Action{Action: "apply", Revision: 1}))
	ok(grant(guest, "invite"))
	ok(grant(guest, "cancel"))
	_, err = c.Invite(ctx, host, guest, id, "测试邀请")
	ok(err)
	ok(m.Change(ctx, guest, id, Action{Action: "withdraw"}))
	empty()
	secondOpen := randomKey()
	guest = user(secondOpen)
	ok(m.Change(ctx, guest, id, Action{Action: "apply", Revision: 1}))
	ok(grant(guest, "review"))
	ok(grant(guest, "cancel"))
	ok(m.Change(ctx, host, id, Action{Action: "reject", UserID: guest}))
	send("review", secondOpen)
	if wx.messages[len(wx.messages)-1].Data["phrase2"]["value"] != "未通过" {
		t.Fatal("missing rejection")
	}
	guest = first
	ok(m.Change(ctx, host, id, Action{Action: "cancel"}))
	send("cancel", guestOpen)
	empty()
	denied(grant(guest, "cancel"))
	for _, fee := range []int64{0, 100} {
		id, err = m.Save(ctx, host, "", MeetupInput{Title: "直接加入", Body: "活动", Category: "桌游", Tags: []string{"策略"}, Start: date(90), End: date(120), Deadline: date(30), Capacity: 3, Meeting: "私密", Area: "公开", RequestID: randomKey(), FeeCents: fee, Usage: "场地"})
		ok(err)
		uid := user(randomKey())
		stale := consent("invite")
		stale.TemplateID = "old-template"
		ok(m.Change(ctx, uid, id, Action{Action: "apply", Revision: 1, Subscriptions: []repository.Subscription{consent("start"), stale, consent("cancel")}}))
		opts, err := svc.Options(ctx, uid)
		ok(err)
		want := 2
		if fee > 0 {
			want = 1
		}
		if len(opts.Active) != want {
			t.Fatal(fee, opts)
		}
		for _, g := range opts.Active {
			if g.Topic != "cancel" && (fee > 0 || g.Topic != "start") {
				t.Fatal(g)
			}
		}
	}
}
