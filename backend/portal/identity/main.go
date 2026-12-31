package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/cache"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/config"
	dbcommon "github.com/Chriss-Leo/jushe-mprogram/backend/common/db"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/rpc"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/starter"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/model"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/service"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/server"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	log "github.com/sirupsen/logrus"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.WithField("reason", err.Error()).Error("identity startup stopped")
		os.Exit(1)
	}
}
func run() error {
	conf, err := config.Load()
	if err != nil {
		return err
	}
	config.SetLogger(conf)
	gin.SetMode(gin.ReleaseMode)
	db, err := dbcommon.Open(conf.Postgres.DSN)
	if err != nil {
		return err
	}
	sql, err := db.DB()
	if err != nil {
		return errors.New("database handle unavailable")
	}
	defer sql.Close()
	if !db.Migrator().HasTable(&model.User{}) {
		return errors.New("identity migration missing")
	}
	for _, table := range []any{&model.Meetup{}, &model.MeetupImage{}, &model.Registration{}} {
		if !db.Migrator().HasTable(table) {
			return errors.New("meetup migration missing; apply 004_meetups.up.sql")
		}
	}
	if !db.Migrator().HasColumn("public.meetup", "place_name") {
		return errors.New("location migration missing; apply 007_locations.up.sql")
	}
	if !db.Migrator().HasTable("public.meetup_favorite") {
		return errors.New("favorite migration missing; apply 006_favorites.up.sql")
	}
	for _, table := range []string{"chat_thread", "chat_message", "meetup_notice", "chat_block", "chat_report"} {
		if !db.Migrator().HasTable("public." + table) {
			return errors.New("chat migration missing; apply 005_chat.up.sql")
		}
	}
	client := redis.NewClient(&redis.Options{Addr: conf.Redis.Addr, Password: conf.Redis.Password, DB: conf.Redis.DB, DialTimeout: 5 * time.Second, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second})
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = client.Ping(ctx).Err(); err != nil {
		return errors.New("redis unavailable")
	}
	type language struct {
		Code string
		EN   string `gorm:"column:en"`
		ZH   string `gorm:"column:zh"`
	}
	var rows []language
	if err = db.WithContext(ctx).Table("public.base_language").Find(&rows).Error; err != nil || len(rows) == 0 {
		return errors.New("language resources missing; apply migrations first")
	}
	pipeline := client.TxPipeline()
	for _, row := range rows {
		if row.EN == "" {
			return errors.New("language fallback missing")
		}
		message, err := json.Marshal(map[string]string{"en": row.EN, "zh": row.ZH})
		if err != nil {
			return errors.New("language resource encoding failed")
		}
		pipeline.HSet(ctx, "i18nMessage", row.Code, string(message))
	}
	if _, err = pipeline.Exec(ctx); err != nil {
		return errors.New("language warmup failed")
	}
	cache.RDB = client
	root, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if !db.Migrator().HasTable("public.wechat_subscription") {
		return errors.New("subscription migration missing; apply 008_subscriptions.up.sql")
	}
	opts, err := service.ParseSubscriptions(conf.WeChat.Subscriptions)
	if err != nil {
		return err
	}
	wx := rpc.NewWeChatClient(conf.WeChat.AppID, conf.WeChat.AppSecret)
	subscriptions := service.SubscriptionSvc{Repo: repository.SubscriptionRepo{DB: db}, AppID: conf.WeChat.AppID, Config: opts, Sender: wx}
	origin := strings.TrimRight(conf.Media.ReviewOrigin, "/")
	if origin != "" || conf.Media.ReviewToken != "" {
		u, e := url.Parse(origin)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || len(conf.Media.ReviewToken) < 3 {
			return errors.New("invalid image review origin or token")
		}
	}
	images := &service.ImageReview{DB: db, Cache: client, WX: wx, Dir: filepath.Join(conf.Media.AvatarDir, ".review"), Origin: origin, Token: conf.Media.ReviewToken}
	srv := server.New(conf, db, client, wx, subscriptions, images)
	if origin != "" {
		go images.Cleanup(root)
	}
	done := make(chan struct{})
	go func() { defer close(done); subscriptions.Run(root) }()
	defer func() { stop(); <-done }()
	log.WithField("service", conf.Server.Name).Info("dependencies ready; starting listener")
	return starter.EnableHTTP(root, fmt.Sprintf(":%d", conf.Server.Port), srv)
}
