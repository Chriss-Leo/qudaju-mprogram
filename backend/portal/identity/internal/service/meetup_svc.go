package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/errs"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/model"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
	_ "golang.org/x/image/webp"
	"image"
	"image/jpeg"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type MeetupSvc struct {
	CheckImage    ImageCheck
	Subscriptions SubscriptionConfig
	Repo          repository.MeetupRepo
	Dir           string
}
type MeetupInput struct {
	Subscriptions []repository.Subscription `json:"subscriptions,omitempty"`
	City          string                    `json:"city"`
	District      string                    `json:"district"`
	PlaceName     string                    `json:"placeName,omitempty"`
	Latitude      *float64                  `json:"latitude,omitempty"`
	Longitude     *float64                  `json:"longitude,omitempty"`
	RequestID     string                    `json:"requestId,omitempty"`
	Revision      int                       `json:"revision"`
	Title         string                    `json:"title"`
	Body          string                    `json:"body"`
	Category      string                    `json:"category"`
	Tags          []string                  `json:"tags"`
	Pictures      []string                  `json:"pictures"`
	Start         string                    `json:"start"`
	End           string                    `json:"end"`
	Deadline      string                    `json:"deadline"`
	Area          string                    `json:"area"`
	Meeting       string                    `json:"meeting,omitempty"`
	Capacity      int                       `json:"capacity"`
	Review        bool                      `json:"review"`
	FeeCents      int64                     `json:"feeCents"`
	Usage         string                    `json:"usage"`
}
type MeetupView struct {
	DistanceM   *int `json:"distanceM,omitempty"`
	HostedCount int  `json:"hostedCount"`
	Favorited   bool `json:"favorited"`
	MeetupInput
	ID         string `json:"id"`
	Host       string `json:"host"`
	HostAvatar string `json:"hostAvatar"`
	Own        bool   `json:"own"`
	Joined     int    `json:"joined"`
	Status     string `json:"status"`
	Cancelled  bool   `json:"cancelled"`
	Closed     bool   `json:"closed"`
	Ended      bool   `json:"ended"`
}
type Action struct {
	Subscriptions []repository.Subscription `json:"subscriptions,omitempty"`
	Action        string                    `json:"action"`
	UserID        int64                     `json:"userId,string"`
	Note          string                    `json:"note"`
	Revision      int                       `json:"revision"`
}

var cn = time.FixedZone("CST", 8*3600)

const layout = "2006-01-02 15:04"

var filename = regexp.MustCompile("^[0-9a-f]{48}[.]jpg$")
var requestID = regexp.MustCompile("^[a-zA-Z0-9_-]{12,80}$")
var allowedTags = map[string][]string{
	"陪拍": {"城市漫步", "人像互拍", "胶片", "夜景"}, "桌游": {"新手友好", "策略", "聚会"},
	"向导": {"探店", "街区漫游", "人文"}, "户外": {"徒步", "骑行", "露营"}, "交友": {"咖啡", "读书", "观影"},
}

func randomKey() string { var b [24]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func invalid() error    { return errs.NewBizError(nil, "meetup_invalid") }
func meetupErr(err error) error {
	switch err {
	case nil:
		return nil
	case repository.ErrConflict:
		return errs.NewBizError(nil, "meetup_conflict")
	case repository.ErrDenied:
		return errs.NewBizError(nil, "meetup_unavailable")
	}
	return errs.NewBizError(errors.New("meetup storage failure"), "meetup_failed")
}
func (s MeetupSvc) Save(ctx context.Context, uid int64, id string, in MeetupInput) (string, error) {
	in.City = strings.TrimSpace(in.City)
	in.District = strings.TrimSpace(in.District)
	in.PlaceName = strings.TrimSpace(in.PlaceName)
	if utf8.RuneCountInString(in.City) > 40 || utf8.RuneCountInString(in.District) > 40 || utf8.RuneCountInString(in.PlaceName) > 150 || (in.District != "" && in.City == "") {
		return "", invalid()
	}
	if in.Latitude != nil || in.Longitude != nil || in.PlaceName != "" {
		if !validPoint(in.Latitude, in.Longitude) || in.City == "" || in.PlaceName == "" {
			return "", invalid()
		}
	}
	start, e1 := time.ParseInLocation(layout, in.Start, cn)
	end, e2 := time.ParseInLocation(layout, in.End, cn)
	deadline, e3 := time.ParseInLocation(layout, in.Deadline, cn)
	if uid <= 0 || (id == "" && !requestID.MatchString(in.RequestID)) {
		return "", invalid()
	}
	if e1 != nil || e2 != nil || e3 != nil || !start.Before(end) || deadline.After(start) || !deadline.After(time.Now()) {
		return "", invalid()
	}
	if in.Capacity <= 0 || in.Capacity > 2147483647 || in.FeeCents < 0 || in.FeeCents > 9007199254740991 {
		return "", invalid()
	}
	if len(in.Pictures) > 9 || len(in.Tags) < 1 || len(in.Tags) > 3 {
		return "", invalid()
	}
	for _, v := range []string{in.Title, in.Body, in.Area, in.Meeting} {
		if strings.TrimSpace(v) == "" {
			return "", invalid()
		}
	}
	if in.FeeCents > 0 && strings.TrimSpace(in.Usage) == "" {
		return "", invalid()
	}
	if in.FeeCents == 0 {
		in.Usage = ""
	}
	for i, v := range in.Tags {
		if !slices.Contains(allowedTags[in.Category], v) || slices.Contains(in.Tags[:i], v) {
			return "", invalid()
		}
	}
	for _, v := range in.Pictures {
		if !filename.MatchString(v) {
			return "", invalid()
		}
	}
	m := model.Meetup{ID: id, OwnerID: uid, RequestID: in.RequestID,
		City: in.City, District: in.District, Latitude: in.Latitude, Longitude: in.Longitude, PlaceName: in.PlaceName, Title: strings.TrimSpace(in.Title), Body: in.Body, Category: in.Category,
		Tags: in.Tags, Pictures: append([]string{}, in.Pictures...),
		StartsAt: start, EndsAt: end, Deadline: deadline,
		Area: in.Area, Meeting: in.Meeting, Capacity: in.Capacity, Review: in.Review,
		FeeCents: in.FeeCents, Usage: in.Usage, Revision: in.Revision}
	if id == "" {
		m.ID = "act-" + randomKey()
	}
	err := s.Repo.Save(ctx, &m, id != "", s.Subscriptions.accepted(in.Subscriptions))
	return m.ID, meetupErr(err)
}
func (s MeetupSvc) List(ctx context.Context, uid int64, id, scope string, offset int) ([]MeetupView, error) {
	return s.list(ctx, uid, id, scope, offset, nil)
}

type Discovery struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Offset    int      `json:"offset"`
}

func validPoint(lat, lon *float64) bool {
	return lat != nil && lon != nil && math.Abs(*lat) <= 90 && math.Abs(*lon) <= 180
}

// Snap both points to a grid before computing distances. Repeated searches
// from different origins must not reveal the exact meeting coordinates.
func distanceM(lat, lon, otherLat, otherLon float64) int {
	rad := func(v float64) float64 { return math.Round(v*1000) / 1000 * math.Pi / 180 }
	a, b := rad(lat), rad(otherLat)
	x, y := math.Sin((b-a)/2), math.Sin((rad(otherLon)-rad(lon))/2)
	meters := 12742000 * math.Asin(math.Min(1, math.Sqrt(x*x+math.Cos(a)*math.Cos(b)*y*y)))
	return int(math.Round(meters/100)) * 100
}
func (s MeetupSvc) Discover(ctx context.Context, uid int64, d Discovery) ([]MeetupView, error) {
	if !validPoint(d.Latitude, d.Longitude) {
		return nil, invalid()
	}
	return s.list(ctx, uid, "", "", d.Offset, &d)
}
func (s MeetupSvc) list(ctx context.Context, uid int64, id, scope string, offset int, d *Discovery) ([]MeetupView, error) {
	if offset < 0 || scope != "" && scope != "hosted" && scope != "mine" && scope != "favorites" || scope != "" && uid == 0 {
		return nil, invalid()
	}
	rows, err := s.Repo.List(ctx, uid, id, scope, offset)
	if err != nil {
		return nil, meetupErr(err)
	}
	out := make([]MeetupView, 0, len(rows))
	now := time.Now()
	for _, r := range rows {
		v := MeetupView{HostedCount: r.HostedCount, Favorited: r.Favorited, ID: r.ID, Host: r.Host, HostAvatar: r.HostAvatar, Own: r.OwnerID == uid, Joined: r.Joined,
			Status: r.Status, Cancelled: r.Cancelled,
			Closed: r.Cancelled || !now.Before(r.Deadline), Ended: !now.Before(r.EndsAt)}
		v.MeetupInput = MeetupInput{City: r.City, District: r.District, Title: r.Title, Body: r.Body,
			Category: r.Category, Tags: r.Tags, Pictures: r.Pictures,
			Start: r.StartsAt.In(cn).Format(layout), End: r.EndsAt.In(cn).Format(layout),
			Deadline: r.Deadline.In(cn).Format(layout), Area: r.Area, Capacity: r.Capacity,
			Review: r.Review, FeeCents: r.FeeCents, Usage: r.Usage, Revision: r.Revision}
		if d != nil && validPoint(r.Latitude, r.Longitude) {
			meters := distanceM(*d.Latitude, *d.Longitude, *r.Latitude, *r.Longitude)
			v.DistanceM = &meters
		}
		if v.Own || !r.Cancelled && (r.Status == "joined" || r.Review && r.Status == "payment") {
			v.Meeting = r.Meeting
			if id != "" {
				v.Latitude, v.Longitude, v.PlaceName = r.Latitude, r.Longitude, r.PlaceName
			}
		}
		if v.Status != "" && v.Status != "withdrawn" && v.Status != "rejected" {
			if v.Cancelled {
				v.Status = "cancelled"
			} else if v.Ended {
				v.Status = "ended"
			} else if v.Status == "joined" && !now.Before(r.StartsAt) {
				v.Status = "ongoing"
			}
		}
		out = append(out, v)
	}
	if id != "" && len(out) == 0 {
		return nil, meetupErr(repository.ErrDenied)
	}
	return out, nil
}
func (s MeetupSvc) Members(ctx context.Context, uid int64, id string) ([]model.Member, error) {
	rows, err := s.Repo.Members(ctx, uid, id)
	return rows, meetupErr(err)
}
func (s MeetupSvc) Change(ctx context.Context, uid int64, id string, a Action) error {
	if a.Action == "favorite" || a.Action == "unfavorite" {
		if uid <= 0 || id == "" {
			return invalid()
		}
		return meetupErr(s.Repo.SetFavorite(ctx, uid, id, a.Action == "favorite"))
	}
	target := uid
	if a.Action == "approve" || a.Action == "reject" {
		target = a.UserID
	}
	if target <= 0 || uid <= 0 || utf8.RuneCountInString(a.Note) > 120 {
		return invalid()
	}
	var grants []repository.Subscription
	if a.Action == "apply" {
		grants = s.Subscriptions.accepted(a.Subscriptions)
	}
	return meetupErr(s.Repo.Change(ctx, id, target, grants, func(m *model.Meetup, r *model.Registration, n int) error {
		now := time.Now()
		if m.Cancelled || !now.Before(m.EndsAt) {
			return repository.ErrConflict
		}
		switch a.Action {
		case "cancel":
			if uid != m.OwnerID {
				return repository.ErrDenied
			}
			m.Cancelled = true
			return nil
		case "withdraw":
			if !slices.Contains([]string{"review", "joined", "payment"}, r.Status) {
				return repository.ErrConflict
			}
			r.Status = "withdrawn"
			return nil
		case "apply":
			if uid == m.OwnerID {
				return repository.ErrDenied
			}
			if m.Revision != a.Revision || !now.Before(m.Deadline) || n >= m.Capacity || !slices.Contains([]string{"", "withdrawn", "rejected"}, r.Status) {
				return repository.ErrConflict
			}
			r.Note = strings.TrimSpace(a.Note)
			if m.Review {
				r.Status = "review"
				return nil
			}
		case "approve", "reject":
			if uid != m.OwnerID {
				return repository.ErrDenied
			}
			if r.Status != "review" {
				return repository.ErrConflict
			}
			if a.Action == "reject" {
				r.Status = "rejected"
				return nil
			}
			if !now.Before(m.StartsAt) || n >= m.Capacity {
				return repository.ErrConflict
			}
		default:
			return repository.ErrDenied
		}
		if m.FeeCents > 0 {
			r.Status = "payment"
		} else {
			r.Status = "joined"
		}
		return nil
	}))
}

func (s MeetupSvc) Upload(ctx context.Context, uid int64, file io.Reader) (string, error) {
	b, err := io.ReadAll(io.LimitReader(file, (10<<20)+1))
	if err != nil || len(b) > 10<<20 {
		return "", invalid()
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || !slices.Contains([]string{"jpeg", "png", "webp"}, format) || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 20000000 {
		return "", invalid()
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return "", invalid()
	}
	var encoded bytes.Buffer
	if err = jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 88}); err != nil || encoded.Len() >= 10<<20 {
		return "", invalid()
	}
	if s.CheckImage == nil {
		return "", ErrImageUnavailable
	}
	if err = s.CheckImage(ctx, uid, 4, encoded.Bytes()); err != nil {
		return "", err
	}
	name := randomKey() + ".jpg"
	if err = os.MkdirAll(s.Dir, 0700); err != nil {
		return "", meetupErr(err)
	}
	path := filepath.Join(s.Dir, name)
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", meetupErr(err)
	}
	_, err = dst.Write(encoded.Bytes())
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = s.Repo.AddImage(ctx, model.MeetupImage{Name: name, OwnerID: uid})
	}
	if err != nil {
		os.Remove(path)
		return "", meetupErr(err)
	}
	return name, nil
}
func (s MeetupSvc) Image(ctx context.Context, name string) (string, bool) {
	if !filename.MatchString(name) || !s.Repo.Visible(ctx, name) {
		return "", false
	}
	return filepath.Join(s.Dir, name), true
}
