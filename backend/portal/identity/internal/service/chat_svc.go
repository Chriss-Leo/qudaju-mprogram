package service

import (
	"context"
	"errors"
	"github.com/Chriss-Leo/qudaju-mprogram/backend/common/errs"
	"github.com/Chriss-Leo/qudaju-mprogram/backend/portal/identity/internal/model"
	"github.com/Chriss-Leo/qudaju-mprogram/backend/portal/identity/internal/repository"
	"strings"
	"unicode/utf8"
)

type ChatSvc struct{ Repo repository.ChatRepo }

func chatError(e error) error {
	if e == nil {
		return nil
	}
	if errors.Is(e, repository.ErrDenied) || errors.Is(e, repository.ErrConflict) {
		return errs.NewBizError(nil, "chat_closed")
	}
	return errs.NewBizError(errors.New("chat storage failure"), "chat_failed")
}
func badChat() error { return errs.NewBizError(nil, "chat_invalid") }
func (s ChatSvc) Inbox(ctx context.Context, uid int64) (model.Inbox, error) {
	v, e := s.Repo.Inbox(ctx, uid)
	return v, chatError(e)
}
func (s ChatSvc) Unread(ctx context.Context, uid int64) (int, error) {
	n, e := s.Repo.Unread(ctx, uid)
	return n, chatError(e)
}
func (s ChatSvc) Read(ctx context.Context, uid, through int64) error {
	if through <= 0 {
		return badChat()
	}
	return chatError(s.Repo.Read(ctx, uid, through))
}
func (s ChatSvc) Invite(ctx context.Context, uid, guest int64, group, note string) (string, error) {
	note = strings.TrimSpace(note)
	if guest <= 0 || note == "" || utf8.RuneCountInString(note) > 120 || strings.ContainsRune(note, 0) {
		return "", badChat()
	}
	id := "chat-" + randomKey()
	return id, chatError(s.Repo.Invite(ctx, uid, guest, group, id, note))
}
func (s ChatSvc) Conversation(ctx context.Context, uid int64, id string, after, before int64) (model.Conversation, error) {
	if id == "" || after < 0 || before < 0 || after > 0 && before > 0 {
		return model.Conversation{}, badChat()
	}
	v, e := s.Repo.Conversation(ctx, uid, id, after, before)
	return v, chatError(e)
}
func (s ChatSvc) Act(ctx context.Context, uid int64, id string, a model.ChatAction) error {
	a.Text = strings.TrimSpace(a.Text)
	switch a.Action {
	case "send", "report":
		if a.Text == "" || strings.ContainsRune(a.Text, 0) || utf8.RuneCountInString(a.Text) > 500 {
			return badChat()
		}
		if a.Action == "send" && !requestID.MatchString(a.ClientID) {
			return badChat()
		}
	case "read", "accept", "reject", "block":
	default:
		return badChat()
	}
	return chatError(s.Repo.Act(ctx, uid, id, a))
}
