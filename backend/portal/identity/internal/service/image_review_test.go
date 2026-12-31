package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/rpc"
	"github.com/go-redis/redis/v8"
	"image"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestUnapprovedMeetupImages(t *testing.T) {
	var src bytes.Buffer
	if err := png.Encode(&src, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatal(err)
	}
	for _, decision := range []error{ErrImagePending, ErrImageRisk, ErrImageUnavailable} {
		svc := MeetupSvc{Dir: t.TempDir(), CheckImage: func(_ context.Context, uid int64, scene int, jpg []byte) error {
			if scene != 4 || uid != 12 || !bytes.HasPrefix(jpg, []byte{255, 216}) {
				t.Fatal("expected normalized meetup image")
			}
			return decision
		}}
		name, err := svc.Upload(context.Background(), 12, bytes.NewReader(src.Bytes()))
		files, e := os.ReadDir(svc.Dir)
		if err != decision || name != "" || e != nil || len(files) > 0 {
			t.Fatal("unapproved image stored")
		}
	}
}
func TestReviewRedis(t *testing.T) {
	addr := os.Getenv("IMAGE_TEST_REDIS")
	if addr == "" {
		t.Skip("test Redis required")
	}
	cache := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("IMAGE_TEST_PASSWORD")})
	defer cache.Close()
	ctx := context.Background()
	r := ImageReview{WX: rpc.NewWeChatClient(randomKey(), "mock"), Cache: cache, Token: "test", Origin: "https://example.org", Dir: t.TempDir()}
	data := []byte("test")
	key := r.key("image", fmt.Sprintf("12:4:%x", sha256.Sum256(data)))
	for result, want := range map[string]error{"pass": nil, "risky": ErrImageRisk, "review": ErrImageRisk, "bad": ErrImageUnavailable} {
		trace := randomKey()
		if err := r.Complete(ctx, trace, result); err != nil {
			t.Fatal(err)
		}
		if err := r.Complete(ctx, trace, "pass"); err != nil {
			t.Fatal(err)
		}
		if err := cache.Set(ctx, key, trace, time.Minute).Err(); err != nil {
			t.Fatal(err)
		}
		if err := r.Check(ctx, 12, 4, data); err != want {
			t.Fatal(result, err)
		}
		cache.Del(ctx, r.key("result", trace), key)
	}
}
