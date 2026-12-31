package controller

import (
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/consts/errcode"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/request"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/model"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/service"
	"github.com/gin-gonic/gin"
	"strconv"
)

type Chat struct {
	Guard *Moderation
	Svc   service.ChatSvc
}

func (h Chat) Inbox(c *gin.Context) {
	v, e := h.Svc.Inbox(c.Request.Context(), actor(c))
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, v)
}
func (h Chat) Unread(c *gin.Context) {
	v, e := h.Svc.Unread(c.Request.Context(), actor(c))
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, v)
}
func (h Chat) Read(c *gin.Context) {
	var input struct {
		Through int64 `json:"through,string"`
	}
	if c.ShouldBindJSON(&input) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	if e := h.Svc.Read(c.Request.Context(), actor(c), input.Through); e != nil {
		request.Fail(c, e)
		return
	}
	request.OKEmpty(c)
}
func (h Chat) Invite(c *gin.Context) {
	var input struct {
		UserID int64  `json:"userId,string"`
		Note   string `json:"note"`
	}
	if c.ShouldBindJSON(&input) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	if !h.Guard.allow(c, 3, input.Note) {
		return
	}
	id, e := h.Svc.Invite(c.Request.Context(), actor(c), input.UserID, c.Param("id"), input.Note)
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, gin.H{"id": id})
}
func (h Chat) Conversation(c *gin.Context) {
	after, e1 := strconv.ParseInt(c.DefaultQuery("after", "0"), 10, 64)
	before, e2 := strconv.ParseInt(c.DefaultQuery("before", "0"), 10, 64)
	if e1 != nil || e2 != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	v, e := h.Svc.Conversation(c.Request.Context(), actor(c), c.Param("id"), after, before)
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, v)
}
func (h Chat) Act(c *gin.Context) {
	var a model.ChatAction
	if c.ShouldBindJSON(&a) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	if a.Action == "send" && !h.Guard.allow(c, 3, a.Text) {
		return
	}
	if e := h.Svc.Act(c.Request.Context(), actor(c), c.Param("id"), a); e != nil {
		request.Fail(c, e)
		return
	}
	request.OKEmpty(c)
}
