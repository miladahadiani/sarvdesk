package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type HelpRequest struct{}

type helpRequestForm struct {
	Id   uint `json:"id"`
	Done bool `json:"done"`
}

func (ct *HelpRequest) List(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	response.Success(c, gin.H{"list": service.AllService.HelpRequestService.HelpRequests(), "can_delete": service.AllService.UserService.IsAdmin(u)})
}

func (ct *HelpRequest) Open(c *gin.Context) {
	response.Success(c, service.AllService.HelpRequestService.OpenHelpRequests())
}

func changeHelpRequest(c *gin.Context, change func(f *helpRequestForm) error) {
	f := &helpRequestForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.Id == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if err := change(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}

func (ct *HelpRequest) Done(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	changeHelpRequest(c, func(f *helpRequestForm) error {
		return service.AllService.HelpRequestService.SetHelpRequestDone(f.Id, f.Done, u.Username)
	})
}

func (ct *HelpRequest) Delete(c *gin.Context) {
	changeHelpRequest(c, func(f *helpRequestForm) error {
		return service.AllService.HelpRequestService.DeleteHelpRequest(f.Id)
	})
}
