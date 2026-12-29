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

func (ct *System) Updates(c *gin.Context) {
	response.Success(c, service.AllService.HostService.HostUpdates())
}

// Ask passes a request on to the server. Everything except looking for updates needs a code.
func (ct *System) Ask(c *gin.Context) {
	f := &struct {
		Action    string `json:"action"`
		Auto      bool   `json:"auto"`
		RestartAt string `json:"restart_at"`
		Code      string `json:"code"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	u := service.AllService.UserService.CurUser(c)
	if f.Action != "check" {
		if err := service.AllService.TwoFactorService.ConfirmTwoFactor(u.Id, f.Code); err != nil {
			recordWrongCode(c, err)
			response.Fail(c, 101, err.Error())
			return
		}
	}
	if err := service.AllService.HostService.AskHost(f.Action, f.Auto, f.RestartAt, u.Username, c.ClientIP()); err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, nil)
}
