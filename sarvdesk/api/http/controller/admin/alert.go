package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type Alert struct{}

type mailForm struct {
	model.MailSetting
	Password string `json:"password"`
}

func (ct *Alert) Detail(c *gin.Context) {
	m := service.AllService.AlertService.MailSetting()
	response.Success(c, gin.H{
		"enabled": m.Enabled, "host": m.Host, "port": m.Port, "security": m.Security, "username": m.Username,
		"from": m.From, "to": m.To, "has_password": m.Password != "",
	})
}

func (ct *Alert) Recent(c *gin.Context) {
	response.Success(c, service.AllService.AlertService.RecentAlerts(c.Query("all") != ""))
}

func readMailForm(c *gin.Context) *model.MailSetting {
	f := &mailForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return nil
	}
	m := &model.MailSetting{Enabled: f.Enabled, Host: f.Host, Port: f.Port, Security: f.Security, Username: f.Username, Password: f.Password, From: f.From, To: f.To}
	if err := service.AllService.AlertService.PrepareMailSetting(m); err != nil {
		response.Fail(c, 101, err.Error())
		return nil
	}
	return m
}

func (ct *Alert) Save(c *gin.Context) {
	m := readMailForm(c)
	if m == nil {
		return
	}
	u := service.AllService.UserService.CurUser(c)
	if err := service.AllService.AlertService.SaveMailSetting(m, u.Username, c.ClientIP()); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}

func (ct *Alert) Test(c *gin.Context) {
	m := readMailForm(c)
	if m == nil {
		return
	}
	if err := service.AllService.AlertService.SendTestMail(m); err != nil {
		response.Fail(c, 101, "The test was not sent: "+err.Error())
		return
	}
	response.Success(c, nil)
}
