package controller

import (
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/consts/errcode"
	"github.com/Chriss-Leo/jushe-mprogram/backend/common/request"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/repository"
	"github.com/Chriss-Leo/jushe-mprogram/backend/portal/identity/internal/service"
	"github.com/gin-gonic/gin"
)

type Subscription struct{ Svc service.SubscriptionSvc }

func (h Subscription) Options(c *gin.Context) {
	data, err := h.Svc.Options(c.Request.Context(), actor(c))
	if err != nil {
		request.Fail(c, err)
		return
	}
	request.OK(c, data)
}
func (h Subscription) Grant(c *gin.Context) {
	var g repository.Subscription
	if c.ShouldBindJSON(&g) != nil {
		request.Fail(c, errcode.ParameterError)
		return
	}
	if err := h.Svc.Grant(c.Request.Context(), actor(c), g); err != nil {
		request.Fail(c, err)
		return
	}
	request.OKEmpty(c)
}
