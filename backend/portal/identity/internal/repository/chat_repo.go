package repository

import (
	"context"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/model"
	"gorm.io/gorm"
	"time"
)

type ChatRepo struct{ DB *gorm.DB }

func notice(tx *gorm.DB, user int64, id, body string) error {
	return tx.Exec("INSERT INTO public.meetup_notice(user_id,meetup_id,body) VALUES(?,?,?)", user, id, body).Error
}

// Registration changes and inbox effects must commit together.
func registrationEvents(tx *gorm.DB, m model.Meetup, r model.Registration, previous string) error {
	if err := subscriptionEvents(tx, m, r, previous); err != nil {
		return err
	}
	if m.Cancelled {
		if err := tx.Exec("UPDATE public.chat_thread SET closed=true WHERE meetup_id=?", m.ID).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO public.meetup_notice(user_id,meetup_id,body)
 SELECT user_id,meetup_id,'局主已取消活动' FROM public.meetup_registration
 WHERE meetup_id=? AND status IN ('review','payment','joined')`, m.ID).Error
	}
	if r.Status == "withdrawn" || r.Status == "rejected" {
		if err := tx.Exec("UPDATE public.chat_thread SET closed=true WHERE meetup_id=? AND guest_id=? AND NOT closed", m.ID, r.UserID).Error; err != nil {
			return err
		}
	}
	if r.Status == "withdrawn" {
		return notice(tx, m.OwnerID, m.ID, "有成员退出或撤回了报名")
	}
	if previous == "review" {
		body := map[string]string{"rejected": "报名申请未通过", "joined": "报名审核通过，已获得名额", "payment": "报名审核通过，等待付款"}[r.Status]
		return notice(tx, r.UserID, m.ID, body)
	}
	body := map[string]string{"review": "收到新的报名申请", "joined": "有新成员报名成功", "payment": "收到新的报名，等待付款"}[r.Status]
	return notice(tx, m.OwnerID, m.ID, body)
}

const activeThread = `NOT t.closed AND NOT m.cancelled AND m.ends_at>clock_timestamp()
 AND r.status IN ('review','payment','joined') AND u.status=1 AND u.deleted_at IS NULL
 AND NOT EXISTS(SELECT 1 FROM public.chat_block b WHERE (b.user_id=t.host_id AND b.peer_id=t.guest_id) OR (b.user_id=t.guest_id AND b.peer_id=t.host_id))`
const threadJoin = ` FROM public.chat_thread t JOIN public.meetup m ON m.id=t.meetup_id
 JOIN public.meetup_registration r ON r.meetup_id=t.meetup_id AND r.user_id=t.guest_id
 JOIN public.auth_user u ON u.id=CASE WHEN t.host_id=? THEN t.guest_id ELSE t.host_id END
 WHERE (t.host_id=? OR t.guest_id=?) `

func threads(tx *gorm.DB, uid int64, id string) ([]model.Thread, error) {
	list := []model.Thread{}
	q := `SELECT t.id,t.meetup_id,m.title,u.id AS peer_id,u.nickname,u.avatar_url AS avatar,
 t.guest_id=? AS incoming,t.note,t.status,t.seen,t.updated_at,NOT (` + activeThread + `) AS closed,
 COALESCE((SELECT body FROM public.chat_message WHERE thread_id=t.id ORDER BY id DESC LIMIT 1),'') AS last_text,
 (SELECT count(*) FROM public.chat_message WHERE thread_id=t.id AND sender_id<>? AND NOT seen) AS unread` + threadJoin
	args := []any{uid, uid, uid, uid, uid}
	if id != "" {
		q += " AND t.id=?"
		args = append(args, id)
	}
	e := tx.Raw(q+" ORDER BY t.updated_at DESC", args...).Scan(&list).Error
	return list, e
}
func (r ChatRepo) Inbox(ctx context.Context, uid int64) (model.Inbox, error) {
	tx := r.DB.WithContext(ctx)
	list, e := threads(tx, uid, "")
	result := model.Inbox{Threads: list, Notices: []model.Notice{}}
	if e != nil {
		return result, e
	}
	e = tx.Raw(`SELECT n.id,n.meetup_id,n.body,n.seen,n.created_at,m.title FROM public.meetup_notice n
 JOIN public.meetup m ON m.id=n.meetup_id WHERE n.user_id=? ORDER BY n.id DESC`, uid).Scan(&result.Notices).Error
	return result, e
}
func (r ChatRepo) Unread(ctx context.Context, uid int64) (int, error) {
	var n int
	e := r.DB.WithContext(ctx).Raw(`SELECT (SELECT count(*) FROM public.meetup_notice WHERE user_id=? AND NOT seen)
 + (SELECT count(*) FROM public.chat_message c JOIN public.chat_thread t ON t.id=c.thread_id WHERE NOT c.seen AND c.sender_id<>? AND (t.host_id=? OR t.guest_id=?))
 + (SELECT count(*)`+threadJoin+` AND t.guest_id=? AND t.status='pending' AND NOT t.seen AND `+activeThread+")", uid, uid, uid, uid, uid, uid, uid, uid).Scan(&n).Error
	return n, e
}
func (r ChatRepo) Read(ctx context.Context, uid, through int64) error {
	return r.DB.WithContext(ctx).Exec("UPDATE public.meetup_notice SET seen=true WHERE user_id=? AND id<=? AND NOT seen", uid, through).Error
}
func (r ChatRepo) Conversation(ctx context.Context, uid int64, id string, after, before int64) (model.Conversation, error) {
	tx := r.DB.WithContext(ctx)
	result := model.Conversation{Messages: []model.ChatMessage{}}
	list, e := threads(tx, uid, id)
	if e != nil {
		return result, e
	}
	if len(list) != 1 || id == "" {
		return result, ErrDenied
	}
	result.Thread = list[0]
	if result.Thread.Status != "accepted" {
		return result, nil
	}
	q := tx.Table("public.chat_message").Select("id,sender_id=? AS mine,body,created_at", uid).Where("thread_id=?", id)
	if after > 0 {
		q = q.Where("id>?", after).Order("id ASC")
	} else {
		if before > 0 {
			q = q.Where("id<?", before)
		}
		q = q.Order("id DESC")
	}
	e = q.Limit(50).Scan(&result.Messages).Error
	return result, e
}
func (r ChatRepo) Invite(ctx context.Context, uid, guest int64, group, id, note string) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, e := locked(tx, group)
		if e != nil {
			return e
		}
		if m.OwnerID != uid || guest == uid {
			return ErrDenied
		}
		if m.Cancelled || !time.Now().Before(m.EndsAt) {
			return ErrConflict
		}
		res := tx.Exec(`INSERT INTO public.chat_thread(id,meetup_id,host_id,guest_id,note)
 SELECT ?,r.meetup_id,?,r.user_id,? FROM public.meetup_registration r JOIN public.auth_user u ON u.id=r.user_id
 WHERE r.meetup_id=? AND r.user_id=? AND r.status IN ('review','payment','joined') AND u.status=1 AND u.deleted_at IS NULL
 AND NOT EXISTS(SELECT 1 FROM public.chat_block WHERE (user_id=? AND peer_id=?) OR (user_id=? AND peer_id=?))
 ON CONFLICT DO NOTHING`, id, uid, note, group, guest, uid, guest, guest, uid)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrConflict
		}
		return enqueue(tx, guest, group, "invite", id)
	})
}

// Serialize sends with withdrawal and cancellation using the same parent lock.
func (r ChatRepo) Act(ctx context.Context, uid int64, id string, a model.ChatAction) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var group string
		if e := tx.Raw("SELECT meetup_id FROM public.chat_thread WHERE id=? AND (host_id=? OR guest_id=?)", id, uid, uid).Scan(&group).Error; e != nil {
			return e
		}
		if group == "" {
			return ErrDenied
		}
		if _, e := locked(tx, group); e != nil {
			return e
		}
		list, e := threads(tx, uid, id)
		if e != nil {
			return e
		}
		if len(list) != 1 {
			return ErrDenied
		}
		t := list[0]
		switch a.Action {
		case "read":
			if t.Incoming && !t.Seen {
				if e = tx.Exec("UPDATE public.chat_thread SET seen=true WHERE id=?", id).Error; e != nil {
					return e
				}
			}
			if a.Through > 0 {
				return tx.Exec("UPDATE public.chat_message SET seen=true WHERE thread_id=? AND sender_id<>? AND id<=? AND NOT seen", id, uid, a.Through).Error
			}
			return nil
		case "report":
			return tx.Exec("INSERT INTO public.chat_report(thread_id,reporter_id,reason) VALUES(?,?,?) ON CONFLICT DO NOTHING", id, uid, a.Text).Error
		case "block":
			return tx.Exec("INSERT INTO public.chat_block(user_id,peer_id) VALUES(?,?) ON CONFLICT DO NOTHING", uid, t.PeerID).Error
		}
		if t.Closed {
			return ErrConflict
		}
		switch a.Action {
		case "accept", "reject":
			if !t.Incoming || t.Status != "pending" {
				return ErrConflict
			}
			status, body := "accepted", "对方已接受聊天邀请"
			if a.Action == "reject" {
				status, body = "rejected", "对方已拒绝聊天邀请"
			}
			if e = tx.Exec("UPDATE public.chat_thread SET seen=true,status=?,updated_at=now() WHERE id=?", status, id).Error; e != nil {
				return e
			}
			return notice(tx, t.PeerID, group, body)
		case "send":
			if t.Status != "accepted" {
				return ErrConflict
			}
			res := tx.Exec("INSERT INTO public.chat_message(thread_id,sender_id,client_id,body) VALUES(?,?,?,?) ON CONFLICT DO NOTHING", id, uid, a.ClientID, a.Text)
			if res.Error != nil || res.RowsAffected == 0 {
				return res.Error
			}
			return tx.Exec("UPDATE public.chat_thread SET updated_at=now() WHERE id=?", id).Error
		}
		return ErrDenied
	})
}
