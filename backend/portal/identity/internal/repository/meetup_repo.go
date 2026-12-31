package repository

import (
	"context"
	"errors"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

var ErrConflict = errors.New("meetup conflict")
var ErrDenied = errors.New("meetup unavailable")

type MeetupRepo struct{ DB *gorm.DB }

func (r MeetupRepo) List(ctx context.Context, uid int64, id, scope string, offset int) ([]model.MeetupRow, error) {
	var rows []model.MeetupRow
	q := r.DB.WithContext(ctx).Model(&model.Meetup{}).
		Select("meetup.*,f.user_id IS NOT NULL AS favorited,(SELECT count(*) FROM public.meetup h WHERE h.owner_id=u.id AND NOT h.cancelled) AS hosted_count,u.nickname AS host,u.avatar_url AS host_avatar,coalesce(mine.status,'') AS status,(SELECT count(*) FROM public.meetup_registration j WHERE j.meetup_id=meetup.id AND j.status='joined') AS joined").
		Joins("JOIN public.auth_user u ON u.id=meetup.owner_id AND u.deleted_at IS NULL AND u.status=1").
		Joins("LEFT JOIN public.meetup_favorite f ON f.meetup_id=meetup.id AND f.user_id=?", uid).
		Joins("LEFT JOIN public.meetup_registration mine ON mine.meetup_id=meetup.id AND mine.user_id=?", uid)
	switch {
	case id != "":
		q = q.Where("meetup.id=? AND (NOT meetup.cancelled OR meetup.owner_id=? OR mine.user_id IS NOT NULL)", id, uid)
	case scope == "hosted":
		q = q.Where("meetup.owner_id=?", uid)
	case scope == "favorites":
		q = q.Where("f.user_id IS NOT NULL AND NOT meetup.cancelled").Order("f.created_at DESC")
	case scope == "mine":
		q = q.Where("mine.user_id IS NOT NULL")
	default:
		q = q.Where("NOT meetup.cancelled AND meetup.ends_at>now()")
	}
	err := q.Order("meetup.created_at DESC, meetup.id DESC").Offset(offset).Limit(50).Find(&rows).Error
	return rows, err
}
func (r MeetupRepo) Members(ctx context.Context, uid int64, id string) ([]model.Member, error) {
	var rows []model.Member
	var n int64
	if err := r.DB.WithContext(ctx).Model(&model.Meetup{}).Where("id=? AND owner_id=?", id, uid).Count(&n).Error; err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, ErrDenied
	}
	err := r.DB.WithContext(ctx).Table("public.meetup_registration AS m").Select("m.*,(SELECT count(*) FROM public.meetup h WHERE h.owner_id=u.id AND NOT h.cancelled) AS hosted_count,u.nickname,u.avatar_url AS avatar").Joins("JOIN public.auth_user u ON u.id=m.user_id").Where("m.meetup_id=? AND m.status IN ('review','joined','payment')", id).Order("m.updated_at").Find(&rows).Error
	return rows, err
}
func (r MeetupRepo) AddImage(ctx context.Context, img model.MeetupImage) error {
	return r.DB.WithContext(ctx).Create(&img).Error
}
func (r MeetupRepo) Visible(ctx context.Context, name string) bool {
	var n int64
	return r.DB.WithContext(ctx).Table("public.meetup_image i").Joins("JOIN public.meetup m ON m.id=i.meetup_id").Where("i.name=? AND NOT m.cancelled", name).Count(&n).Error == nil && n == 1
}
func locked(tx *gorm.DB, id string) (model.Meetup, error) {
	var m model.Meetup
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrDenied
	}
	return m, err
}
func (r MeetupRepo) Save(ctx context.Context, m *model.Meetup, edit bool, grants []Subscription) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if edit {
			old, err := locked(tx, m.ID)
			if err != nil {
				return err
			}
			if old.OwnerID != m.OwnerID {
				return ErrDenied
			}
			if old.Cancelled || old.Revision != m.Revision || !time.Now().Before(old.StartsAt) {
				return ErrConflict
			}
			var n int64
			if err = tx.Model(&model.Registration{}).Where("meetup_id=? AND status IN ('review','payment','joined')", m.ID).Count(&n).Error; err != nil {
				return err
			}
			if n > 0 {
				return ErrConflict
			}
			m.RequestID = old.RequestID
			m.CreatedAt = old.CreatedAt
			m.Revision++
			if err = tx.Save(m).Error; err != nil {
				return err
			}
		} else {
			m.Revision = 1
			result := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "owner_id"}, {Name: "request_id"}}, DoNothing: true}).Create(m)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				var prior model.Meetup
				if err := tx.Where("owner_id=? AND request_id=?", m.OwnerID, m.RequestID).Take(&prior).Error; err != nil {
					return err
				}
				m.ID = prior.ID
				return nil
			}
		}
		images := tx.Model(&model.MeetupImage{}).Where("meetup_id=?", m.ID)
		if len(m.Pictures) > 0 {
			images = images.Where("name NOT IN ?", m.Pictures)
		}
		if err := images.Update("meetup_id", nil).Error; err != nil {
			return err
		}
		if len(m.Pictures) > 0 {
			res := tx.Model(&model.MeetupImage{}).Where("owner_id=? AND name IN ? AND (meetup_id IS NULL OR meetup_id=?)", m.OwnerID, m.Pictures, m.ID).Update("meetup_id", m.ID)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != int64(len(m.Pictures)) {
				return ErrDenied
			}
		}
		if !edit {
			saveConsents(tx, m.ID, m.OwnerID, grants)
		}
		return nil
	})
}

// Every mutation, including cancellation, locks the parent before counting seats.
func (r MeetupRepo) Change(ctx context.Context, id string, uid int64, grants []Subscription, fn func(*model.Meetup, *model.Registration, int) error) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := locked(tx, id)
		if err != nil {
			return err
		}
		var reg model.Registration
		err = tx.Where("meetup_id=? AND user_id=?", id, uid).Take(&reg).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		reg.MeetupID = id
		reg.UserID = uid
		var n int64
		if err = tx.Model(&model.Registration{}).Where("meetup_id=? AND status='joined'", id).Count(&n).Error; err != nil {
			return err
		}
		previous := reg.Status
		if err = fn(&m, &reg, int(n)); err != nil {
			return err
		}
		if err = registrationEvents(tx, m, reg, previous); err != nil {
			return err
		}
		if m.Cancelled {
			return tx.Model(&m).Update("cancelled", true).Error
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&reg).Error; err != nil {
			return err
		}
		saveConsents(tx, m.ID, uid, grants)
		return nil
	})
}

// SetFavorite is independent of registration and never consumes a seat.
func (r MeetupRepo) SetFavorite(ctx context.Context, uid int64, id string, saved bool) error {
	db := r.DB.WithContext(ctx)
	if !saved {
		return db.Exec("DELETE FROM public.meetup_favorite WHERE user_id=? AND meetup_id=?", uid, id).Error
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var exists bool
		if err := tx.Raw(`SELECT true FROM public.meetup m JOIN public.auth_user u ON u.id=m.owner_id
    WHERE m.id=? AND NOT m.cancelled AND u.status=1 AND u.deleted_at IS NULL FOR SHARE OF m`, id).Scan(&exists).Error; err != nil {
			return err
		}
		if !exists {
			return ErrDenied
		}
		return tx.Exec("INSERT INTO public.meetup_favorite(user_id,meetup_id) VALUES (?,?) ON CONFLICT DO NOTHING", uid, id).Error
	})
}
