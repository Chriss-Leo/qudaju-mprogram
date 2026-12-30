package model

import "time"

type Meetup struct {
	City, District, PlaceName        string
	Latitude, Longitude              *float64
	ID                               string `gorm:"primaryKey"`
	OwnerID                          int64
	RequestID, Title, Body, Category string
	Tags                             []string `gorm:"serializer:json;type:jsonb"`
	Pictures                         []string `gorm:"serializer:json;type:jsonb"`
	StartsAt, EndsAt, Deadline       time.Time
	Area, Meeting                    string
	Capacity                         int
	Review                           bool
	FeeCents                         int64
	Usage                            string
	Cancelled                        bool
	Revision                         int
	CreatedAt                        time.Time
}

func (Meetup) TableName() string { return "public.meetup" }

type MeetupImage struct {
	Name      string `gorm:"primaryKey"`
	OwnerID   int64
	MeetupID  *string
	CreatedAt time.Time
}

func (MeetupImage) TableName() string { return "public.meetup_image" }

type Registration struct {
	MeetupID  string    `gorm:"primaryKey" json:"-"`
	UserID    int64     `gorm:"primaryKey" json:"userId,string"`
	Status    string    `json:"status"`
	Note      string    `json:"note"`
	UpdatedAt time.Time `json:"-"`
}

func (Registration) TableName() string { return "public.meetup_registration" }

type Member struct {
	HostedCount int `json:"hostedCount"`
	Registration
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}
type MeetupRow struct {
	HostedCount int
	Favorited   bool
	Meetup
	Host, HostAvatar, Status string
	Joined                   int
}
