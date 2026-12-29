package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

// These codes let the app show its own text in the customer's language.
const (
	helpTextWrong = 101
	helpTooMany   = 102
	helpFailed    = 103
)

// Help takes requests from the customer app, which has no account.
type Help struct{}

func readHelp(c *gin.Context, f interface{}) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, helpTextWrong, response.TranslateMsg(c, "ParamsError"))
		return false
	}
	return true
}

func (h *Help) Ask(c *gin.Context) {
	f := &struct {
		Id      string `json:"id" binding:"required"`
		Name    string `json:"name"`
		Contact string `json:"contact"`
		Message string `json:"message"`
	}{}
	if !readHelp(c, f) {
		return
	}
	r := &model.HelpRequest{Device: f.Id, Name: f.Name, Contact: f.Contact, Message: f.Message, Ip: c.ClientIP()}
	err := service.AllService.HelpRequestService.AddHelpRequest(r)
	switch {
	case err == nil:
		response.Success(c, gin.H{"token": r.Token})
	case errors.Is(err, service.ErrRequestText):
		response.Fail(c, helpTextWrong, err.Error())
	case errors.Is(err, service.ErrRequestMany):
		response.Fail(c, helpTooMany, err.Error())
	default:
		service.Logger.Error("Help request: ", err)
		response.Fail(c, helpFailed, response.TranslateMsg(c, "OperationFailed"))
	}
}

type helpToken struct {
	Token string `json:"token"`
}

func (h *Help) State(c *gin.Context) {
	f := &helpToken{}
	if readHelp(c, f) {
		response.Success(c, gin.H{"state": service.AllService.HelpRequestService.HelpRequestState(f.Token)})
	}
}

func (h *Help) Cancel(c *gin.Context) {
	f := &helpToken{}
	if !readHelp(c, f) {
		return
	}
	if err := service.AllService.HelpRequestService.CancelHelpRequest(f.Token); err != nil {
		response.Fail(c, helpFailed, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}
