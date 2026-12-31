package controller

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Chriss-Leo/jushe-mprogram/backend/common/rpc"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type Moderation struct {
	DB    *gorm.DB
	Cache redis.UniversalClient
	WX    *rpc.WeChatClient
}

var limitWrites = redis.NewScript(`
local count=redis.call('INCR',KEYS[1])
if count==1 then redis.call('EXPIRE',KEYS[1],60) end
return count`)

var transfer = regexp.MustCompile(`(私下转账|先转账再报名|先交押金|扫码付押金|加微信付款)`)
var contact = regexp.MustCompile(`(手机号|电话|联系我|微信号|微信|加我|vx|v信)[:：为]?([1][3-9][0-9]{9}|[a-zA-Z][a-zA-Z0-9_-]{5,19})`)

func localRisk(text string, public bool) bool {
	compact := strings.ToLower(strings.Join(strings.Fields(text), ""))
	return transfer.MatchString(compact) || public && contact.MatchString(compact)
}

func (m *Moderation) allow(c *gin.Context, scene int, parts ...string) bool {
	if m == nil {
		return true
	}
	uid := actor(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	fail := func(code string) bool { c.AbortWithStatusJSON(200, gin.H{"code": code, "msg": code}); return false }
	limit := map[int]int64{1: 6, 2: 10, 3: 30, 4: 5, 5: 30}[scene]
	key := fmt.Sprintf("moderation:%s:%d:%d", m.WX.AppID, uid, scene)
	count, err := limitWrites.Run(ctx, m.Cache, []string{key}).Int64()
	if err != nil {
		return fail("content_unavailable")
	}
	if count > limit {
		return fail("content_frequent")
	}
	content := strings.TrimSpace(strings.Join(parts, "\n"))
	if content == "" {
		return true
	}
	if localRisk(content, scene == 1 || scene == 4) {
		return fail("content_risky")
	}
	var open string
	if err := m.DB.WithContext(ctx).Raw("SELECT wechat_open_id FROM public.auth_user WHERE id=? AND wechat_app_id=?", uid, m.WX.AppID).Scan(&open).Error; err != nil || open == "" {
		return fail("content_unavailable")
	}
	chars := []rune(content)
	for len(chars) > 0 {
		size := min(2000, len(chars))
		switch m.WX.CheckText(ctx, open, scene, string(chars[:size])) {
		case "pass":
		case "risky":
			return fail("content_risky")
		case "review":
			return fail("content_review")
		default:
			return fail("content_unavailable")
		}
		chars = chars[size:]
	}
	return true
}
