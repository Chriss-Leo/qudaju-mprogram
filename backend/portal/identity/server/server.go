package server

import (
	"context"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/config"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/request/middleware"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/rpc"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/starter"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/controller"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
	"path/filepath"
)

type IdentityServer struct{ GSrv *gin.Engine }
type Dependency struct {
	Moderation    *controller.Moderation
	Subscriptions service.SubscriptionSvc
	ChatSvc       service.ChatSvc
	MeetupSvc     service.MeetupSvc
	IdentitySvc   *service.IdentitySvc
	ProfileSvc    *service.ProfileSvc
	Ready         func(context.Context) error
}

func New(conf *config.Config, db *gorm.DB, redis redis.UniversalClient, wx *rpc.WeChatClient, subscriptions service.SubscriptionSvc, images *service.ImageReview) starter.Server {
	svc := service.NewIdentitySvc(repository.NewIdentityRepo(db), repository.NewSessionRepo(redis), wx, conf.WeChat.AppID, conf.Auth.TTL)
	deps := Dependency{Moderation: &controller.Moderation{DB: db, Cache: redis, WX: wx}, Subscriptions: subscriptions,
		ChatSvc:     service.ChatSvc{Repo: repository.ChatRepo{DB: db}},
		MeetupSvc:   service.MeetupSvc{CheckImage: images.Check, Subscriptions: subscriptions.Config, Repo: repository.MeetupRepo{DB: db}, Dir: filepath.Join(conf.Media.AvatarDir, "meetups")},
		IdentitySvc: svc,
		ProfileSvc:  &service.ProfileSvc{CheckImage: images.Check, Users: repository.NewIdentityRepo(db), Profiles: repository.NewProfileRepo(db), AvatarDir: conf.Media.AvatarDir},
		Ready: func(ctx context.Context) error {
			sql, err := db.DB()
			if err != nil {
				return err
			}
			if err = sql.PingContext(ctx); err != nil {
				return err
			}
			return redis.Ping(ctx).Err()
		},
	}
	r := gin.New()
	r.ContextWithFallback = true
	_ = r.SetTrustedProxies(nil)
	middleware.RegisterMdl(r, conf.Server.Origins)
	if images.Origin != "" {
		review := controller.ReviewEndpoint{Images: images}
		r.GET("/v1/review/images/:ticket", review.Preview)
		r.GET("/v1/review/wechat", review.Callback)
		r.POST("/v1/review/wechat", review.Callback)
	}
	RegisterApiRoutes(r, &deps)
	RegisterRemoteRoutes(r, &deps)
	return &IdentityServer{GSrv: r}
}
func (s *IdentityServer) GetGinSrv() *gin.Engine { return s.GSrv }
