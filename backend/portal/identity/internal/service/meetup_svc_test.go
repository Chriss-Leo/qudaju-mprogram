package service

import (
	"bytes"
	"context"
	"fmt"
	"github.com/Chriss-Leo/qudaju-mprogram/backend/common/db"
	"github.com/Chriss-Leo/qudaju-mprogram/backend/portal/identity/internal/repository"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMeetupDB(t *testing.T) {
	dsn := os.Getenv("MEETUP_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated migrated test DB")
	}
	g, e := db.Open(dsn)
	if e != nil {
		t.Fatal(e)
	}
	var name string
	if e = g.Raw("SELECT current_database()").Scan(&name).Error; e != nil || !strings.HasPrefix(name, "qudaju_test_") {
		t.Fatal("isolated DB required")
	}
	ctx := context.Background()
	svc := MeetupSvc{Repo: repository.MeetupRepo{DB: g}, Dir: t.TempDir()}
	var ids [3]int64
	for i := range ids {
		if e = g.Raw("INSERT INTO public.auth_user(wechat_app_id,wechat_open_id) VALUES('test',?) RETURNING id", randomKey()).Scan(&ids[i]).Error; e != nil {
			t.Fatal(e)
		}
	}
	host, a, b := ids[0], ids[1], ids[2]
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 10, 10)))
	pic, e := svc.Upload(ctx, host, &buf)
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := svc.Image(ctx, pic); ok {
		t.Fatal("unbound image")
	}
	date := func(h int) string { return time.Now().In(cn).Add(time.Duration(h) * time.Hour).Format(layout) }
	form := MeetupInput{Title: "周末", Body: "散步", Category: "陪拍", Tags: []string{"城市漫步"}, Pictures: []string{pic}, RequestID: randomKey(), Start: date(2), End: date(3), Deadline: date(1), Meeting: "private", Area: "上海", Capacity: 1}
	if _, e = svc.Save(ctx, a, "", form); e == nil {
		t.Fatal("foreign picture")
	}
	id, e := svc.Save(ctx, host, "", form)
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := svc.Image(ctx, pic); !ok {
		t.Fatal("missing image")
	}
	if retry, e := svc.Save(ctx, host, "", form); e != nil || retry != id {
		t.Fatal("duplicate publish")
	}
	rows, e := svc.List(ctx, 0, id, "", 0)
	if e != nil || len(rows) != 1 || rows[0].Meeting != "" || len(rows[0].Pictures) != 1 {
		t.Fatalf("public view %+v %v", rows, e)
	}
	form.Revision = 1
	if _, e = svc.Save(ctx, host, id, form); e != nil {
		t.Fatal(e)
	}
	ch := make(chan error, 2)
	for _, u := range []int64{a, b} {
		go func() { ch <- svc.Change(ctx, u, id, Action{Action: "apply", Revision: 2}) }()
	}
	if (<-ch == nil) == (<-ch == nil) {
		t.Fatal("one seat must yield one success")
	}
	members, e := svc.Members(ctx, host, id)
	if e != nil || len(members) != 1 {
		t.Fatal(e, len(members))
	}
	winner := members[0].UserID
	rows, e = svc.List(ctx, winner, "", "mine", 0)
	if e != nil || len(rows) != 1 || rows[0].Joined != 1 || rows[0].Meeting != "private" {
		t.Fatal(fmt.Sprint(rows, e))
	}
	if e = svc.Change(ctx, winner, id, Action{Action: "withdraw"}); e != nil {
		t.Fatal(e)
	}
	form.Revision = 2
	form.Review = true
	form.FeeCents = 100
	form.Usage = "场地"
	if _, e = svc.Save(ctx, host, id, form); e != nil {
		t.Fatal(e)
	}
	if e = svc.Change(ctx, a, id, Action{Action: "apply", Revision: 3}); e != nil {
		t.Fatal(e)
	}
	if e = svc.Change(ctx, b, id, Action{Action: "approve", UserID: a}); e == nil {
		t.Fatal("unauthorized")
	}
	if e = svc.Change(ctx, host, id, Action{Action: "approve", UserID: a}); e != nil {
		t.Fatal(e)
	}
	rows, e = svc.List(ctx, a, id, "", 0)
	if e != nil || rows[0].Status != "payment" || rows[0].Joined != 0 || rows[0].Meeting == "" {
		t.Fatal("payment state", e)
	}
	if e = svc.Change(ctx, host, id, Action{Action: "cancel"}); e != nil {
		t.Fatal(e)
	}
	if _, ok := svc.Image(ctx, pic); ok {
		t.Fatal("cancelled image")
	}
}
