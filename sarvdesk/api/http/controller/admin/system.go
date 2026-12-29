package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type System struct{}

func (ct *System) State(c *gin.Context) {
	response.Success(c, service.AllService.SystemService.SystemState())
}
