package model

import "time"

type Thread struct {
	ID        string    `json:"id"`
	MeetupID  string    `json:"groupId"`
	Title     string    `json:"title"`
	PeerID    int64     `json:"peerId,string"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Incoming  bool      `json:"incoming"`
	Note      string    `json:"note"`
	Status    string    `json:"status"`
	Closed    bool      `json:"closed"`
	Seen      bool      `json:"seen"`
	LastText  string    `json:"lastText"`
	Unread    int       `json:"unread"`
	UpdatedAt time.Time `json:"updatedAt"`
}
type Notice struct {
	ID        int64     `json:"id,string"`
	MeetupID  string    `json:"groupId"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Seen      bool      `json:"seen"`
	CreatedAt time.Time `json:"createdAt"`
}
type ChatMessage struct {
	ID        int64     `json:"id,string"`
	Mine      bool      `json:"mine"`
	Body      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}
type Inbox struct {
	Threads []Thread `json:"threads"`
	Notices []Notice `json:"notices"`
}
type Conversation struct {
	Thread   Thread        `json:"thread"`
	Messages []ChatMessage `json:"messages"`
}
type ChatAction struct {
	Action   string `json:"action"`
	Text     string `json:"text"`
	ClientID string `json:"clientId"`
	Through  int64  `json:"through,string"`
}
