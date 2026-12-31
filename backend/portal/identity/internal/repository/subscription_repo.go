package repository

import (
	"context"
	"time"

	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/model"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type SubscriptionRepo struct{ DB *gorm.DB }
type Subscription struct {
	MeetupID   string `json:"meetupId"`
	Topic      string `json:"topic"`
	TemplateID string `json:"templateId"`
	RequestID  string `json:"requestId,omitempty"`
}

func (r SubscriptionRepo) Active(ctx context.Context, user int64) ([]Subscription, error) {
	rows := []Subscription{}
	err := r.DB.WithContext(ctx).Raw(`SELECT s.meetup_id,s.topic,s.template_id FROM public.wechat_subscription s
 JOIN public.meetup m ON m.id=s.meetup_id WHERE s.user_id=? AND (s.state IN ('waiting','queued','sending') OR
 (s.topic='start' AND s.state IN ('sent','unknown') AND m.starts_at>now())) AND m.ends_at>now()`, user).Scan(&rows).Error
	return rows, err
}

// Serialize consent with registration changes. A repeated callback cannot renew a consumed grant.
func (r SubscriptionRepo) Grant(ctx context.Context, user int64, s Subscription) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := locked(tx, s.MeetupID)
		if err != nil {
			return err
		}
		now := time.Now()
		if m.Cancelled || !now.Before(m.EndsAt) {
			return ErrConflict
		}
		if s.Topic == "application" {
			if m.OwnerID != user || !now.Before(m.Deadline) {
				return ErrDenied
			}
		} else {
			var status string
			if err := tx.Raw("SELECT status FROM public.meetup_registration WHERE user_id=? AND meetup_id=?", user, m.ID).Scan(&status).Error; err != nil {
				return err
			}
			if status != "review" && status != "joined" && status != "payment" {
				return ErrDenied
			}
			switch s.Topic {
			case "review":
				if status != "review" {
					return ErrConflict
				}
			case "start":
				if status != "joined" || !now.Before(m.StartsAt) {
					return ErrConflict
				}
				var delivered bool
				if err := tx.Raw("SELECT EXISTS(SELECT 1 FROM public.wechat_subscription WHERE meetup_id=? AND user_id=? AND topic='start' AND state IN ('sent','unknown'))", m.ID, user).Scan(&delivered).Error; err != nil {
					return err
				}
				if delivered {
					return ErrConflict
				}
			case "invite":
				var exists bool
				if err := tx.Raw("SELECT EXISTS(SELECT 1 FROM public.chat_thread WHERE meetup_id=? AND guest_id=? AND NOT closed)", m.ID, user).Scan(&exists).Error; err != nil {
					return err
				}
				if exists {
					return ErrConflict
				}
			case "cancel":
			default:
				return ErrDenied
			}
		}
		// A changed template requires new consent. Do not deliver an older template instead.
		if err := tx.Exec("UPDATE public.wechat_subscription SET state='skipped',updated_at=now() WHERE user_id=? AND meetup_id=? AND topic=? AND template_id<>? AND state IN ('waiting','queued')", user, m.ID, s.Topic, s.TemplateID).Error; err != nil {
			return err
		}
		res := tx.Exec(`INSERT INTO public.wechat_subscription(user_id,meetup_id,topic,template_id,request_id)
  VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING`, user, m.ID, s.Topic, s.TemplateID, s.RequestID)
		if res.Error != nil || res.RowsAffected == 1 {
			return res.Error
		}
		var active bool
		if err := tx.Raw(`SELECT EXISTS(SELECT 1 FROM public.wechat_subscription WHERE user_id=? AND meetup_id=? AND topic=? AND template_id=? AND request_id=? AND state IN ('waiting','queued','sending'))`, user, m.ID, s.Topic, s.TemplateID, s.RequestID).Scan(&active).Error; err != nil {
			return err
		}
		if !active {
			return ErrConflict
		}
		return nil
	})
}

func enqueue(tx *gorm.DB, user int64, id, topic, value string) error {
	return tx.Exec(`UPDATE public.wechat_subscription SET state='queued',event_value=?,next_at=now(),updated_at=now()
 WHERE user_id=? AND meetup_id=? AND topic=? AND state='waiting'`, value, user, id, topic).Error
}
func subscriptionEvents(tx *gorm.DB, m model.Meetup, reg model.Registration, previous string) error {
	if m.Cancelled {
		return tx.Exec(`UPDATE public.wechat_subscription s SET updated_at=now(),next_at=now(),
   state=CASE WHEN topic='cancel' AND EXISTS(SELECT 1 FROM public.meetup_registration r WHERE r.meetup_id=s.meetup_id AND r.user_id=s.user_id AND r.status IN ('review','payment','joined')) THEN 'queued' ELSE 'skipped' END
   WHERE meetup_id=? AND state IN ('waiting','queued')`, m.ID).Error
	}
	if reg.Status == "withdrawn" || reg.Status == "rejected" {
		if err := tx.Exec(`UPDATE public.wechat_subscription SET state='skipped',updated_at=now() WHERE meetup_id=? AND user_id=? AND state IN ('waiting','queued') AND NOT (topic='review' AND ?='rejected')`, m.ID, reg.UserID, reg.Status).Error; err != nil {
			return err
		}
		if reg.Status == "withdrawn" {
			return nil
		}
	}
	if previous == "review" {
		return enqueue(tx, reg.UserID, m.ID, "review", reg.Status)
	}
	// Discard a stale rejection when the member has already applied again.
	if err := tx.Exec("UPDATE public.wechat_subscription SET state='skipped',updated_at=now() WHERE user_id=? AND meetup_id=? AND topic='review' AND state='queued'", reg.UserID, m.ID).Error; err != nil {
		return err
	}
	return enqueue(tx, m.OwnerID, m.ID, "application", reg.Status)
}

type Delivery struct {
	ID                                                     int64
	Attempts                                               int
	MeetupID, Topic, TemplateID, EventValue, Title, OpenID string
	StartsAt                                               time.Time
	Eligible                                               bool
}

func (r SubscriptionRepo) Schedule(ctx context.Context) error {
	tx := r.DB.WithContext(ctx)
	if err := tx.Exec(`UPDATE public.wechat_subscription SET state='unknown',updated_at=now() WHERE state='sending' AND updated_at<now()-interval '5 minutes'`).Error; err != nil {
		return err
	}
	return tx.Exec(`UPDATE public.wechat_subscription s SET updated_at=now(),next_at=now(),
 state=CASE WHEN m.cancelled OR m.ends_at<=now() OR (topic='start' AND m.starts_at<=now()) OR (topic='application' AND m.deadline<=now()) THEN 'skipped' ELSE 'queued' END
 FROM public.meetup m WHERE s.meetup_id=m.id AND s.state='waiting' AND (m.cancelled OR m.ends_at<=now()
 OR (topic='application' AND m.deadline<=now()) OR (topic='start' AND m.starts_at<=now()+interval '1 hour'))`).Error
}

// Claim in one statement. No database locks are held during the WeChat request.
func (r SubscriptionRepo) Claim(ctx context.Context, app string) (Delivery, error) {
	var job Delivery
	err := r.DB.WithContext(ctx).Raw(`WITH picked AS (
 SELECT id FROM public.wechat_subscription WHERE state='queued' AND next_at<=now() ORDER BY next_at,id LIMIT 1 FOR UPDATE SKIP LOCKED
 ), job AS (
 UPDATE public.wechat_subscription SET state='sending',updated_at=now(),attempts=attempts+1 WHERE id IN (SELECT id FROM picked) RETURNING *
 )
 SELECT s.id,s.attempts,s.meetup_id,s.topic,s.template_id,s.event_value,m.title,m.starts_at,u.wechat_open_id AS open_id,
 u.wechat_app_id=? AND u.status=1 AND u.deleted_at IS NULL AND h.status=1 AND h.deleted_at IS NULL AND
 CASE s.topic
 WHEN 'cancel' THEN m.cancelled AND r.status IN ('review','joined','payment')
 WHEN 'review' THEN NOT m.cancelled AND r.status=s.event_value AND m.ends_at>now()
 WHEN 'application' THEN NOT m.cancelled AND m.owner_id=s.user_id AND m.ends_at>now()
 WHEN 'start' THEN NOT m.cancelled AND r.status='joined' AND m.starts_at>now()
 WHEN 'invite' THEN EXISTS(SELECT 1 FROM public.chat_thread t WHERE t.id=s.event_value AND t.meetup_id=m.id AND t.guest_id=s.user_id AND t.status='pending' AND `+activeThread+`)
 END AS eligible
 FROM job s JOIN public.auth_user u ON u.id=s.user_id JOIN public.meetup m ON m.id=s.meetup_id JOIN public.auth_user h ON h.id=m.owner_id
 LEFT JOIN public.meetup_registration r ON r.meetup_id=m.id AND r.user_id=s.user_id`, app).Scan(&job).Error
	return job, err
}
func (r SubscriptionRepo) Finish(ctx context.Context, id int64, state string, code int, delay int) error {
	return r.DB.WithContext(ctx).Exec(`UPDATE public.wechat_subscription SET state=?,error_code=?,updated_at=now(),next_at=now()+? * interval '1 second' WHERE id=? AND state='sending'`, state, code, delay, id).Error
}

// Grant uses a nested GORM transaction (savepoint). An invalid or stale
// selection must not roll back the publication or the other reminders.
func saveConsents(tx *gorm.DB, id string, user int64, grants []Subscription) {
	repo := SubscriptionRepo{DB: tx}
	for _, g := range grants {
		g.MeetupID = id
		if err := repo.Grant(tx.Statement.Context, user, g); err != nil && err != ErrConflict && err != ErrDenied {
			log.Warn("optional subscription write failed")
		}
	}
}
