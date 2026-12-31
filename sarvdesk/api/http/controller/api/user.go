package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	apiResp "github.com/lejianwen/rustdesk-api/v2/http/response/api"
	"github.com/lejianwen/rustdesk-api/v2/service"
	"net/http"
)

type User struct {
}

// currentUser 当前用户
// @Tags 用户
// @Summary 用户信息
// @Description 用户信息
// @Accept  json
// @Produce  json
// @Success 200 {object} apiResp.UserPayload
// @Failure 500 {object} response.Response
// @Router /currentUser [get]
// @Security token
//func (u *User) currentUser(c *gin.Context) {
//	user := service.AllService.UserService.CurUser(c)
//	up := (&apiResp.UserPayload{}).FromName(user)
//	c.JSON(http.StatusOK, up)
//}

// Info 用户信息
// @Tags 用户
// @Summary 用户信息
// @Description 用户信息
// @Accept  json
// @Produce  json
// @Success 200 {object} apiResp.UserPayload
// @Failure 500 {object} response.Response
// @Router /currentUser [get]
// @Security token
func (u *User) Info(c *gin.Context) {
	user := service.AllService.UserService.CurUser(c)
	up := (&apiResp.UserPayload{}).FromUser(user)
	c.JSON(http.StatusOK, up)
}

// Connect answers the ID server, which asks this with the technician's token before every session.
func (u *User) Connect(c *gin.Context) {
	user := service.AllService.UserService.CurUser(c)
	id := c.Query("id")
	if !service.AllService.PeerService.MayConnect(user, id) {
		name := service.AllService.PeerService.FindById(id).Hostname
		service.AllService.AlertService.SendAlert("access:"+user.Username, "refused connection by "+user.Username,
			fmt.Sprintf("%s tried to open the computer %s (%s), which is not in their groups.", user.Username, id, name))
		c.JSON(http.StatusForbidden, gin.H{"error": "No access to this computer"})
		return
	}
	// An ID server that sends no address cannot tell where the computer is, so the list then lets nobody in.
	why, err := service.AllService.AccessService.Refusal(id, c.Query("ip"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Access check failed"})
		return
	}
	switch why {
	case service.RefusedBlocked:
		c.JSON(http.StatusLocked, gin.H{"error": why})
	case service.RefusedUnknown:
		c.JSON(http.StatusPreconditionRequired, gin.H{"error": why})
	case service.RefusedNetwork:
		c.JSON(http.StatusUnavailableForLegalReasons, gin.H{"error": why})
	default:
		service.AllService.ReportService.Allowed(user.Id, id)
		c.JSON(http.StatusOK, gin.H{})
	}
}
