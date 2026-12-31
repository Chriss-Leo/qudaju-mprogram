package service

import (
	"bytes"
	"context"
	"fmt"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/db"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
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
	if e = g.Raw("SELECT current_database()").Scan(&name).Error; e != nil || !strings.HasPrefix(name, "jushe_test_") {
		t.Fatal("isolated DB required")
	}
	ctx := context.Background()
	svc := MeetupSvc{Repo: repository.MeetupRepo{DB: g}, Dir: t.TempDir(), CheckImage: func(context.Context, int64, int, []byte) error { return nil }}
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
	lat, lon := 31.2231, 121.4452
	form.City, form.District, form.PlaceName = "上海", "静安区", "private pin"
	form.Latitude = &lat
	if _, err := svc.Save(ctx, host, "", form); err == nil {
		t.Fatal("missing longitude")
	}
	form.Longitude = &lon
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
	if e != nil || len(rows) != 1 || rows[0].Meeting != "" || rows[0].Latitude != nil || rows[0].PlaceName != "" || rows[0].City != "上海" || len(rows[0].Pictures) != 1 {
		t.Fatalf("public view %+v %v", rows, e)
	}
	from := 31.233
	near, err := svc.Discover(ctx, 0, Discovery{Latitude: &from, Longitude: &lon})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range near {
		if v.ID != id {
			continue
		}
		found = true
		if v.DistanceM == nil || *v.DistanceM != 1100 || v.PlaceName != "" || v.Latitude != nil || v.Longitude != nil || v.Meeting != "" {
			t.Fatal("distance or privacy", v)
		}
	}
	if !found {
		t.Fatal("missing nearby activity")
	}
	if _, err := svc.Discover(ctx, 0, Discovery{Latitude: &lon, Longitude: &lat}); err == nil {
		t.Fatal("invalid origin")
	}
	if _, err := svc.List(ctx, 0, "", "favorites", 0); err == nil {
		t.Fatal("anonymous favorites")
	}
	if err := svc.Change(ctx, 0, id, Action{Action: "favorite"}); err == nil {
		t.Fatal("anonymous write")
	}
	for _, op := range []string{"favorite", "favorite", "unfavorite", "unfavorite", "favorite"} {
		if err := svc.Change(ctx, a, id, Action{Action: op}); err != nil {
			t.Fatal(err)
		}
		list, err := svc.List(ctx, a, "", "favorites", 0)
		if err != nil {
			t.Fatal(err)
		}
		if op == "favorite" {
			if len(list) != 1 || list[0].ID != id || !list[0].Favorited || list[0].HostedCount != 1 || list[0].Meeting != "" || list[0].Joined != 0 {
				t.Fatal("favorite visibility", list)
			}
		} else if len(list) != 0 {
			t.Fatal("unfavorite")
		}
	}
	if other, err := svc.List(ctx, b, "", "favorites", 0); err != nil || len(other) != 0 {
		t.Fatal("cross-account leak")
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
	details, err := svc.List(ctx, winner, id, "", 0)
	if err != nil || len(details) != 1 || details[0].Latitude == nil || *details[0].Latitude != lat || details[0].PlaceName != "private pin" {
		t.Fatal("missing authorized pin", err)
	}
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

	if list, err := svc.List(ctx, a, "", "favorites", 0); err != nil || len(list) != 0 {
		t.Fatal("cancelled favorites")
	}
	if err := svc.Change(ctx, b, id, Action{Action: "favorite"}); err == nil {
		t.Fatal("saved cancelled event")
	}
}
