package service

import (
	"context"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/db"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/model"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
	"os"
	"strings"
	"testing"
	"time"
)

func TestChatDB(t *testing.T) {
	dsn := os.Getenv("MEETUP_TEST_DSN")
	if dsn == "" {
		t.Skip("requires migrated test database")
	}
	g, e := db.Open(dsn)
	if e != nil {
		t.Fatal(e)
	}
	var dbname string
	if e = g.Raw("select current_database()").Scan(&dbname).Error; e != nil || !strings.HasPrefix(dbname, "jushe_test_") {
		t.Fatal("isolated DB required")
	}
	ctx := context.Background()
	m := MeetupSvc{Repo: repository.MeetupRepo{DB: g}}
	c := ChatSvc{Repo: repository.ChatRepo{DB: g}}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	denied := func(e error) {
		t.Helper()
		if e == nil {
			t.Fatal("unexpected success")
		}
	}
	user := func() int64 {
		var id int64
		ok(g.Raw("insert into public.auth_user(wechat_app_id,wechat_open_id) values ('test',?) returning id", randomKey()).Scan(&id).Error)
		return id
	}
	host, guest, other := user(), user(), user()
	date := func(h int) string { return time.Now().In(cn).Add(time.Duration(h) * time.Hour).Format(layout) }
	lat, lon := 31.2231, 121.4452
	group, e := m.Save(ctx, host, "", MeetupInput{Title: "桌游", Body: "活动", Category: "桌游", Tags: []string{"策略"}, Start: date(2), End: date(4), Deadline: date(1), Review: true, Capacity: 3, Meeting: "A", Area: "B",
		City: "上海", PlaceName: "测试点", Latitude: &lat, Longitude: &lon, RequestID: randomKey()})
	ok(e)
	apply := func() { ok(m.Change(ctx, guest, group, Action{Action: "apply", Revision: 1})) }
	unread := func(uid int64, want int) {
		t.Helper()
		n, e := c.Unread(ctx, uid)
		ok(e)
		if n != want {
			t.Fatalf("unread %d != %d", n, want)
		}
	}
	_, e = c.Invite(ctx, host, guest, group, "你好")
	denied(e)
	checkDetail := func(status string, joined int, visible bool) {
		t.Helper()
		rows, err := m.List(ctx, guest, group, "", 0)
		ok(err)
		if len(rows) != 1 || rows[0].Status != status || rows[0].Joined != joined {
			t.Fatalf("expected %s with %d seats taken, got %+v", status, joined, rows)
		}
		p := rows[0]
		if visible {
			if p.Meeting != "A" || p.PlaceName != "测试点" || p.Latitude == nil || *p.Latitude != lat || p.Longitude == nil || *p.Longitude != lon {
				t.Fatal("approved guest missing meeting details")
			}
		} else if p.Meeting != "" || p.PlaceName != "" || p.Latitude != nil || p.Longitude != nil {
			t.Fatal("meeting details leaked", status)
		}
	}
	apply()
	checkDetail("review", 0, false)
	unread(host, 1)
	inbox, e := c.Inbox(ctx, host)
	ok(e)
	ok(c.Read(ctx, host, inbox.Notices[0].ID))
	unread(host, 0)
	_, e = c.Invite(ctx, other, guest, group, "你好")
	denied(e)
	id, e := c.Invite(ctx, host, guest, group, "你好")
	ok(e)
	unread(guest, 1)
	_, e = c.Invite(ctx, host, guest, group, "重复")
	denied(e)
	_, e = c.Conversation(ctx, other, id, 0, 0)
	denied(e)
	act := func(uid int64, a string) error {
		return c.Act(ctx, uid, id, model.ChatAction{Action: a, Text: "消息", ClientID: "client-test-0001"})
	}
	denied(act(host, "accept"))
	denied(act(host, "send"))
	ok(act(guest, "accept"))
	unread(guest, 0)
	ok(act(host, "send"))
	ok(act(host, "send"))
	unread(guest, 1)
	v, e := c.Conversation(ctx, guest, id, 0, 0)
	ok(e)
	if len(v.Messages) != 1 || v.Messages[0].Mine || v.Thread.PeerID != host {
		t.Fatal(v)
	}
	ok(c.Act(ctx, guest, id, model.ChatAction{Action: "read", Through: v.Messages[0].ID}))
	unread(guest, 0)
	checkDetail("review", 0, false)
	ok(m.Change(ctx, host, group, Action{Action: "approve", UserID: guest}))
	checkDetail("joined", 1, true)
	ok(act(guest, "send"))
	ok(m.Change(ctx, guest, group, Action{Action: "withdraw"}))
	checkDetail("withdrawn", 0, false)
	denied(act(host, "send"))
	apply()
	v, e = c.Conversation(ctx, host, id, 0, 0)
	ok(e)
	if !v.Thread.Closed || len(v.Messages) != 2 {
		t.Fatal(v)
	}
	id, e = c.Invite(ctx, host, guest, group, "再邀请")
	ok(e)
	ok(act(guest, "reject"))
	denied(act(guest, "accept"))
	ok(m.Change(ctx, host, group, Action{Action: "reject", UserID: guest}))
	apply()
	id, e = c.Invite(ctx, host, guest, group, "您好")
	ok(e)
	ok(act(guest, "report"))
	ok(act(guest, "block"))
	denied(act(guest, "accept"))
	ok(m.Change(ctx, other, group, Action{Action: "apply", Revision: 1}))
	id, e = c.Invite(ctx, host, other, group, "你好")
	ok(e)
	ok(act(other, "accept"))
	ok(m.Change(ctx, host, group, Action{Action: "cancel"}))
	denied(act(other, "send"))
}
