package service

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/Chriss-Leo/jushe-mprogram/backend/common/rpc"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
	log "github.com/sirupsen/logrus"
)

type Template struct {
	ID     string            `json:"id"`
	Fields map[string]string `json:"fields"`
}
type SubscriptionConfig struct {
	State     string              `json:"state"`
	Templates map[string]Template `json:"templates"`
}

var subscriptionMeetupID = regexp.MustCompile(`^act-[0-9a-f]{48}$`)
var templateID = regexp.MustCompile(`^[a-zA-Z0-9_-]{10,128}$`)
var fieldKey = regexp.MustCompile(`^(thing|phrase|time|date)[1-9][0-9]*$`)
var labels = map[string]string{"application": "有新报名", "review": "审核结果", "start": "即将开始", "cancel": "已取消", "invite": "聊天邀请"}

func ParseSubscriptions(raw string) (SubscriptionConfig, error) {
	var conf SubscriptionConfig
	if raw == "" {
		return conf, nil
	}
	invalid := errors.New("invalid WeChat subscription configuration")
	if json.Unmarshal([]byte(raw), &conf) != nil || (conf.State != "developer" && conf.State != "trial" && conf.State != "formal") {
		return conf, invalid
	}
	ids := map[string]bool{}
	for topic, t := range conf.Templates {
		if labels[topic] == "" || !templateID.MatchString(t.ID) || ids[t.ID] || len(t.Fields) == 0 || len(t.Fields) > 5 {
			return conf, invalid
		}
		ids[t.ID] = true
		for k, v := range t.Fields {
			if !fieldKey.MatchString(k) {
				return conf, invalid
			}
			switch {
			case strings.HasPrefix(k, "thing") && (v == "title" || v == "status" || v == "message"):
			case strings.HasPrefix(k, "phrase") && v == "status":
			case (strings.HasPrefix(k, "date") || strings.HasPrefix(k, "time")) && v == "start":
			default:
				return conf, invalid
			}
		}
	}
	return conf, nil
}

type SubscriptionSender interface {
	SendSubscription(context.Context, rpc.SubscribeMessage) int
}
type SubscriptionSvc struct {
	Repo   repository.SubscriptionRepo
	Config SubscriptionConfig
	AppID  string
	Sender SubscriptionSender
}
type SubscriptionOptions struct {
	Templates map[string]string         `json:"templates"`
	Active    []repository.Subscription `json:"active"`
}

func (s SubscriptionSvc) Options(ctx context.Context, user int64) (SubscriptionOptions, error) {
	result := SubscriptionOptions{Templates: map[string]string{}, Active: []repository.Subscription{}}
	if len(s.Config.Templates) == 0 {
		return result, nil
	}
	for key, t := range s.Config.Templates {
		result.Templates[key] = t.ID
	}
	rows, err := s.Repo.Active(ctx, user)
	result.Active = rows
	return result, meetupErr(err)
}
func (s SubscriptionSvc) Grant(ctx context.Context, user int64, g repository.Subscription) error {
	t, ok := s.Config.Templates[g.Topic]
	if !ok || user <= 0 || g.TemplateID != t.ID || !requestID.MatchString(g.RequestID) || !subscriptionMeetupID.MatchString(g.MeetupID) {
		return invalid()
	}
	return meetupErr(s.Repo.Grant(ctx, user, g))
}
func buildMessage(j repository.Delivery, t Template, state string) rpc.SubscribeMessage {
	status := labels[j.Topic]
	page := "pages/service-detail/index?id=" + j.MeetupID
	switch j.Topic {
	case "application":
		page = "pages/group-members/index?id=" + j.MeetupID
	case "review":
		status = map[string]string{"joined": "已通过", "payment": "待付款", "rejected": "未通过"}[j.EventValue]
	case "invite":
		page = "pages/chat-invitation/index?id=" + j.EventValue
	case "cancel":
		page = "pages/my-registrations/index"
	}
	msg := rpc.SubscribeMessage{To: j.OpenID, Template: t.ID, Page: page, State: state, Data: map[string]map[string]string{}}
	for key, kind := range t.Fields {
		value := status
		switch kind {
		case "title":
			value = strings.Join(strings.Fields(j.Title), " ")
		case "message":
			value = status + "，点击查看详情"
		case "start":
			format := "2006-01-02 15:04"
			if strings.HasPrefix(key, "date") {
				format = "2006-01-02"
			}
			value = j.StartsAt.In(cn).Format(format)
		}
		chars := []rune(value)
		if len(chars) > 20 {
			value = string(chars[:20])
		}
		msg.Data[key] = map[string]string{"value": value}
	}
	return msg
}

func (s SubscriptionSvc) Deliver(ctx context.Context) (bool, error) {
	job, err := s.Repo.Claim(ctx, s.AppID)
	if err != nil || job.ID == 0 {
		return false, err
	}
	state, code, delay := "skipped", 0, 0
	if t, ok := s.Config.Templates[job.Topic]; ok && job.Eligible && job.TemplateID == t.ID {
		send, cancel := context.WithTimeout(ctx, 20*time.Second)
		code = s.Sender.SendSubscription(send, buildMessage(job, t, s.Config.State))
		cancel()
		switch {
		case code == 0:
			state = "sent"
		case code == rpc.DeliveryUnknown:
			state = "unknown"
		case (code == -1 || code == 45009 || code == rpc.TokenUnavailable) && job.Attempts < 3:
			state = "queued"
			delay = 30 * job.Attempts * job.Attempts
		default:
			state = "failed"
		}
		if code != 0 {
			log.WithFields(log.Fields{"job": job.ID, "code": code, "state": state}).Warn("subscription delivery incomplete")
		}
	}
	return true, s.Repo.Finish(ctx, job.ID, state, code, delay)
}
func (s SubscriptionSvc) Run(ctx context.Context) {
	if len(s.Config.Templates) == 0 {
		return
	}
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		if err := s.Repo.Schedule(ctx); err != nil {
			log.Warn("subscription schedule failed")
		}
		for i := 0; i < 50 && ctx.Err() == nil; i++ {
			found, err := s.Deliver(ctx)
			if err != nil {
				log.Warn("subscription queue unavailable")
				break
			}
			if !found {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Template configuration can change while a form is open. Ignore stale consent
// without failing a valid application or publication.
func (c SubscriptionConfig) accepted(input []repository.Subscription) []repository.Subscription {
	if len(input) > 3 {
		return nil
	}
	var result []repository.Subscription
	for _, g := range input {
		if t, ok := c.Templates[g.Topic]; ok && t.ID == g.TemplateID && requestID.MatchString(g.RequestID) {
			result = append(result, g)
		}
	}
	return result
}
