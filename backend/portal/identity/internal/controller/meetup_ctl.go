package controller

import (
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/consts/errcode"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/request"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/request/middleware"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/service"
	"github.com/gin-gonic/gin"
	"strconv"
)

type Meetup struct {
	Guard *Moderation
	Svc   service.MeetupSvc
}

func actor(c *gin.Context) int64 {
	v, _ := c.Get(middleware.PrincipalKey)
	p, _ := v.(middleware.Principal)
	id, _ := strconv.ParseInt(p.UserID, 10, 64)
	return id
}
func (h Meetup) List(c *gin.Context) {
	offset, e := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if e != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	rows, e := h.Svc.List(c.Request.Context(), actor(c), c.Param("id"), c.Query("scope"), offset)
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, rows)
}
func (h Meetup) Save(c *gin.Context) {
	var input service.MeetupInput
	if c.ShouldBindJSON(&input) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	if !h.Guard.allow(c, 4, append([]string{input.Title, input.Body, input.Usage, input.Area, input.Meeting, input.PlaceName, input.City, input.District, input.Category}, input.Tags...)...) {
		return
	}
	id, e := h.Svc.Save(c.Request.Context(), actor(c), c.Param("id"), input)
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, gin.H{"id": id})
}
func (h Meetup) Change(c *gin.Context) {
	var a service.Action
	if c.ShouldBindJSON(&a) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	if a.Action == "apply" && !h.Guard.allow(c, 2, a.Note) {
		return
	}
	if e := h.Svc.Change(c.Request.Context(), actor(c), c.Param("id"), a); e != nil {
		request.Fail(c, e)
		return
	}
	request.OKEmpty(c)
}
func (h Meetup) Members(c *gin.Context) {
	rows, e := h.Svc.Members(c.Request.Context(), actor(c), c.Param("id"))
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, rows)
}
func (h Meetup) Upload(c *gin.Context) {
	if !h.Guard.allow(c, 5) {
		return
	}
	if c.Request.ParseMultipartForm(2<<20) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	defer c.Request.MultipartForm.RemoveAll()
	file, _, e := c.Request.FormFile("image")
	if e != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	defer file.Close()
	name, e := h.Svc.Upload(c.Request.Context(), actor(c), file)
	if imageFailure(c, e) {
		return
	}
	if e != nil {
		request.Fail(c, e)
		return
	}
	request.OK(c, gin.H{"name": name})
}
func (h Meetup) Image(c *gin.Context) {
	path, ok := h.Svc.Image(c.Request.Context(), c.Param("name"))
	if !ok {
		c.Status(404)
		return
	}
	c.Header("Content-Type", "image/jpeg")
	c.File(path)
}

// Discover accepts the approximate origin in the body, never the URL.
func (h Meetup) Discover(c *gin.Context) {
	var d service.Discovery
	if c.ShouldBindJSON(&d) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	rows, err := h.Svc.Discover(c.Request.Context(), actor(c), d)
	if err != nil {
		request.Fail(c, err)
		return
	}
	request.OK(c, rows)
}
