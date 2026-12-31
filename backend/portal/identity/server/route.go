package server

import (
	"context"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/api"
	remoteapi "github.com/Chriss-Leo/jushe-mprogram/backend/common/api/remote"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/request/middleware"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/controller"
	"github.com/gin-gonic/gin"
)

func RegisterApiRoutes(r *gin.Engine, deps *Dependency) {
	v1 := r.Group("/v1")
	// identity_ctl.go: public exchange; exact registered route only.
	identityGroup := v1.Group("")
	{
		identityGroup.POST(api.WeChatLogin, middleware.LoginRateLimit(deps.IdentitySvc.AllowLogin), middleware.Audit("wechat_login"), controller.WeChatLogin(deps.IdentitySvc))
	}
	auth := middleware.RequireLogin(func(ctx context.Context, token string) (middleware.Principal, error) {
		user, err := deps.IdentitySvc.Me(ctx, token)
		if err != nil {
			return middleware.Principal{}, err
		}
		return middleware.Principal{UserID: user.ID, RoleCodes: []string{"member"}}, nil
	})
	// identity_ctl.go: authentication -> role -> audit -> handler.
	protectedGroup := v1.Group("", auth)
	{
		protectedGroup.GET(api.AuthMe, middleware.ApiPermission("member"), controller.Me(deps.IdentitySvc))
		protectedGroup.POST(api.AuthLogout, middleware.ApiPermission("member"), middleware.Audit("logout"), controller.Logout(deps.IdentitySvc))
		protectedGroup.POST(api.AuthProfile, middleware.ApiPermission("member"), middleware.LoginRateLimit(deps.IdentitySvc.AllowLogin), middleware.Audit("profile_update"), controller.UpdateProfile(deps.ProfileSvc, deps.Moderation))
	}
	// meetup_ctl.go: anonymous browsing, personalized only for verified sessions.
	h := controller.Meetup{Guard: deps.Moderation, Svc: deps.MeetupSvc}
	optional := func(c *gin.Context) {
		if c.GetHeader("Authorization") != "" {
			auth(c)
		}
	}
	v1.GET(api.Meetups, optional, h.List)
	v1.POST(api.Discovery, optional, h.Discover)
	v1.GET(api.Meetup, optional, h.List)
	v1.GET(api.MeetupImage, h.Image)
	member := protectedGroup.Group("", middleware.ApiPermission("member"))
	subscriptions := controller.Subscription{Svc: deps.Subscriptions}
	member.GET(api.Subscriptions, subscriptions.Options)
	member.POST(api.Subscriptions, middleware.Audit("subscribe"), subscriptions.Grant)
	member.POST(api.MeetupUpload, middleware.Audit("meetup_image"), h.Upload)
	member.POST(api.Meetups, middleware.Audit("meetup_create"), h.Save)
	member.POST(api.Meetup, middleware.Audit("meetup_edit"), h.Save)
	member.POST(api.MeetupAction, middleware.Audit("meetup_action"), h.Change)
	member.GET(api.MeetupMembers, middleware.Audit("meetup_members"), h.Members)
	// chat_ctl.go: authenticated participants only.
	chat := controller.Chat{Guard: deps.Moderation, Svc: deps.ChatSvc}
	member.GET(api.Inbox, chat.Inbox)
	member.GET(api.InboxUnread, chat.Unread)
	member.POST(api.InboxRead, chat.Read)
	member.POST(api.Invite, middleware.Audit("chat_invite"), chat.Invite)
	member.GET(api.Thread, chat.Conversation)
	member.POST(api.ThreadAction, middleware.Audit("chat_action"), chat.Act)
	// health_ctl.go: infrastructure probes, no user data.
	healthGroup := r.Group("")
	{
		healthGroup.GET(api.HealthLive, controller.Live())
		healthGroup.GET(api.HealthReady, controller.Ready(deps.Ready))
	}
	v1.GET(api.Avatar, controller.Avatar(deps.ProfileSvc))
}
func RegisterRemoteRoutes(r *gin.Engine, deps *Dependency) {
	_ = deps
	remoteRouter := r.Group(remoteapi.Prefix)
	_ = remoteRouter /* no remote APIs; X-Internal-Call never bypasses authentication */
}
