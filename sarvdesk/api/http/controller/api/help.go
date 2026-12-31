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
	helpGone      = 104
	helpListed    = 30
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
		helpSecret
	}{}
	if !readHelp(c, f) {
		return
	}
	r := &model.HelpRequest{Device: f.Id, Name: f.Name, Contact: f.Contact, Message: f.Message, Ip: c.ClientIP()}
	err := service.AllService.HelpRequestService.AddHelpRequest(r)
	switch {
	case err == nil:
		service.AllService.HelpRequestService.SharePassword(r.Token, f.Password)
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

// helpSecret is the one-time password. Only the Support app sends it, where the customer still has to accept.
type helpSecret struct {
	Password string `json:"password"`
}

func (h *Help) State(c *gin.Context) {
	f := &struct {
		helpToken
		helpSecret
	}{}
	if readHelp(c, f) {
		service.AllService.HelpRequestService.SharePassword(f.Token, f.Password)
		response.Success(c, service.AllService.HelpRequestService.CustomerTicket(f.Token))
	}
}

func (h *Help) Reply(c *gin.Context) {
	f := &struct {
		helpToken
		Text string `json:"text"`
	}{}
	if !readHelp(c, f) {
		return
	}
	err := service.AllService.HelpRequestService.ReplyAsCustomer(f.Token, f.Text)
	switch {
	case err == nil:
		response.Success(c, service.AllService.HelpRequestService.CustomerTicket(f.Token))
	case errors.Is(err, service.ErrRequestText):
		response.Fail(c, helpTextWrong, err.Error())
	case errors.Is(err, service.ErrRequestMany):
		response.Fail(c, helpTooMany, err.Error())
	case errors.Is(err, service.ErrRequestGone):
		response.Fail(c, helpGone, err.Error())
	default:
		service.Logger.Error("Help reply: ", err)
		response.Fail(c, helpFailed, response.TranslateMsg(c, "OperationFailed"))
	}
}

// List shows the app the tickets it keeps the tokens of.
func (h *Help) List(c *gin.Context) {
	f := &struct {
		Tokens []string `json:"tokens"`
	}{}
	if !readHelp(c, f) {
		return
	}
	list := []*service.CustomerTicket{}
	for i, token := range f.Tokens {
		if i == helpListed {
			break
		}
		if t := service.AllService.HelpRequestService.CustomerTicket(token); t.Number > 0 {
			t.Token = token
			list = append(list, t)
		}
	}
	response.Success(c, list)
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
