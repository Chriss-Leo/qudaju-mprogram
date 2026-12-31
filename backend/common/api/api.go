package api

// Identity external APIs: /v1 is added once by the server.
const (
	WeChatLogin  = "/auth/wechat/login"
	AuthMe       = "/auth/me"
	AuthLogout   = "/auth/logout"
	AuthProfile  = "/auth/me/profile"
	Avatar       = "/media/avatars/:name"
	AvatarPrefix = "/v1/media/avatars/"
	HealthLive   = "/health/live"
	HealthReady  = "/health/ready"
)

const (
	Discovery     = "/meetup-discovery"
	Meetups       = "/meetups"
	Meetup        = "/meetups/:id"
	MeetupUpload  = "/meetup-images"
	MeetupImage   = "/meetup-images/:name"
	MeetupAction  = "/meetups/:id/action"
	MeetupMembers = "/meetups/:id/members"
)

const (
	Subscriptions = "/wechat/subscriptions"
	Inbox         = "/inbox"
	InboxUnread   = "/inbox/unread"
	InboxRead     = "/inbox/read"
	Invite        = "/meetups/:id/invite"
	Thread        = "/chats/:id"
	ThreadAction  = "/chats/:id/action"
)
