package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Chriss-Leo/jushe-mprogram/backend/common/rpc"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type ImageCheck func(context.Context, int64, int, []byte) error
type ImageReview struct {
	Dir, Origin, Token string
	DB                 *gorm.DB
	Cache              redis.UniversalClient
	WX                 *rpc.WeChatClient
}

var ErrImageRisk = errors.New("image_risky")
var ErrImagePending = errors.New("image_pending")
var ErrImageUnavailable = errors.New("image_unavailable")

func (r *ImageReview) key(kind, id string) string {
	return "image-check:" + r.WX.AppID + ":" + kind + ":" + id
}
func (r *ImageReview) Preview(ctx context.Context, ticket string) (string, bool) {
	if !filename.MatchString(ticket) {
		return "", false
	}
	name, err := r.Cache.Get(ctx, r.key("ticket", ticket)).Result()
	if err != nil || !filename.MatchString(name) {
		return "", false
	}
	return filepath.Join(r.Dir, name), true
}

// A callback may reach us before the submit HTTP response. Bind the first
// decision to the provider trace, then look it up only via the submitted image.
func (r *ImageReview) Complete(ctx context.Context, trace, decision string) error {
	if trace == "" || len(trace) > 160 {
		return ErrImageUnavailable
	}
	switch decision {
	case "pass", "risky", "review":
	default:
		decision = "failed"
	}
	_, err := r.Cache.SetNX(ctx, r.key("result", trace), decision, time.Hour).Result()
	return err
}

func (r *ImageReview) Check(ctx context.Context, user int64, scene int, data []byte) error {
	if r.Origin == "" || r.Token == "" || len(data) >= 10<<20 {
		return ErrImageUnavailable
	}
	key := r.key("image", fmt.Sprintf("%d:%d:%x", user, scene, sha256.Sum256(data)))
	trace, err := r.Cache.Get(ctx, key).Result()
	if err != nil && err != redis.Nil {
		return ErrImageUnavailable
	}
	if err == redis.Nil {
		if err = r.submit(ctx, user, scene, data, key); err != nil {
			return err
		}
	}
	if trace == "submitting" {
		return ErrImagePending
	}
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	for {
		state, err := r.Cache.Get(ctx, r.key("result", trace)).Result()
		if err != nil && err != redis.Nil {
			return ErrImageUnavailable
		}
		switch state {
		case "pass":
			return nil
		case "review", "risky":
			return ErrImageRisk
		case "failed":
			return ErrImageUnavailable
		}
		select {
		case <-ctx.Done():
			return ErrImageUnavailable
		case <-timeout.C:
			return ErrImagePending
		case <-tick.C:

		}
	}
}
func (r *ImageReview) submit(ctx context.Context, user int64, scene int, data []byte, key string) error {
	lock, err := r.Cache.SetNX(ctx, key, "submitting", 30*time.Second).Result()
	if err != nil {
		return ErrImageUnavailable
	}
	if !lock {
		return nil
	}
	var open string
	if err = r.DB.WithContext(ctx).Raw("SELECT wechat_open_id FROM public.auth_user WHERE id=? AND wechat_app_id=?", user, r.WX.AppID).Scan(&open).Error; err != nil || open == "" {
		return ErrImageUnavailable
	}
	if os.MkdirAll(r.Dir, 0700) != nil {
		return ErrImageUnavailable
	}
	name, ticket := randomKey()+".jpg", randomKey()+".jpg"
	path := filepath.Join(r.Dir, name)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return ErrImageUnavailable
	}
	_, err = file.Write(data)
	closed := file.Close()
	if err != nil || closed != nil {
		os.Remove(path)
		return ErrImageUnavailable
	}
	if r.Cache.Set(ctx, r.key("ticket", ticket), name, 35*time.Minute).Err() != nil {
		os.Remove(path)
		return ErrImageUnavailable
	}
	trace, code := r.WX.SubmitImage(ctx, open, scene, r.Origin+"/v1/review/images/"+ticket)
	if code != 0 {
		os.Remove(path)
		r.Cache.Del(ctx, key)
		return ErrImageUnavailable
	}
	if r.Cache.Set(ctx, key, trace, 35*time.Minute).Err() != nil {
		return ErrImageUnavailable
	}
	return nil
}

func (r *ImageReview) Cleanup(ctx context.Context) {
	for {
		entries, _ := os.ReadDir(r.Dir)
		for _, entry := range entries {
			if !filename.MatchString(entry.Name()) || !entry.Type().IsRegular() {
				continue
			}
			if info, e := entry.Info(); e == nil && time.Since(info.ModTime()) > time.Hour {
				os.Remove(filepath.Join(r.Dir, entry.Name()))
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Minute):
		}
	}
}
