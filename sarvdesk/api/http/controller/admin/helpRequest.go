package admin

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type HelpRequest struct{}

type helpRequestForm struct {
	Id   uint `json:"id"`
	Done bool `json:"done"`
	Take bool `json:"take"`
}

func (ct *HelpRequest) List(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	response.Success(c, gin.H{"list": service.AllService.HelpRequestService.HelpRequests(u), "can_delete": service.AllService.UserService.IsAdmin(u)})
}

func (ct *HelpRequest) Open(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	open, newest := service.AllService.HelpRequestService.OpenHelpRequests(u)
	res := gin.H{"open": open, "newest": newest, "answer": service.AllService.HelpRequestService.NewestCustomerReply(u), "alert": uint(0)}
	if service.AllService.UserService.IsAdmin(u) {
		res["alert"] = service.AllService.AlertService.NewestAlert()
	}
	response.Success(c, res)
}

// mayChange answers with an error when this request is not one that the user can see.
func mayChange(c *gin.Context, id uint) bool {
	if service.AllService.HelpRequestService.MaySee(service.AllService.UserService.CurUser(c), id) {
		return true
	}
	response.Fail(c, 403, response.TranslateMsg(c, "NoAccess"))
	return false
}

func changeHelpRequest(c *gin.Context, change func(f *helpRequestForm) error) {
	f := &helpRequestForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.Id == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if !mayChange(c, f.Id) {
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

func (ct *HelpRequest) Take(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	f := &helpRequestForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.Id == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if !mayChange(c, f.Id) {
		return
	}
	ok, err := service.AllService.HelpRequestService.TakeHelpRequest(f.Id, f.Take, u.Username)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	if !ok {
		response.Fail(c, 101, "Someone else already took this request, or it is closed.")
		return
	}
	response.Success(c, nil)
}

func (ct *HelpRequest) Reply(c *gin.Context) {
	f := &struct {
		Id   uint   `json:"id" binding:"required"`
		Text string `json:"text"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if !mayChange(c, f.Id) {
		return
	}
	u := service.AllService.UserService.CurUser(c)
	err := service.AllService.HelpRequestService.ReplyAsTechnician(f.Id, f.Text, u.Username)
	if errors.Is(err, service.ErrRequestText) {
		response.Fail(c, 101, "Write an answer of at most 2000 characters.")
		return
	}
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}

func (ct *HelpRequest) Delete(c *gin.Context) {
	changeHelpRequest(c, func(f *helpRequestForm) error {
		return service.AllService.HelpRequestService.DeleteHelpRequest(f.Id)
	})
}

func (ct *HelpRequest) Books(c *gin.Context) {
	list, err := service.AllService.HelpRequestService.Books(service.AllService.UserService.CurUser(c))
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, list)
}

func (ct *HelpRequest) ToBook(c *gin.Context) {
	f := &struct {
		Book     uint   `json:"book"`
		Computer string `json:"computer"`
		Name     string `json:"name"`
		Note     string `json:"note"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	err := service.AllService.HelpRequestService.ToBook(service.AllService.UserService.CurUser(c), f.Book, f.Computer, f.Name, f.Note)
	if errors.Is(err, service.ErrRequestText) {
		response.Fail(c, 101, "Check the Sarvdesk ID, and shorten the name or the note.")
		return
	}
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}
