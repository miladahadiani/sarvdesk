package admin

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/global"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

const twoFactorPanel = "panel"

type twoFactorForm struct {
	Challenge string `json:"challenge"`
	Code      string `json:"code"`
	Platform  string `json:"platform"`
	Id        uint   `json:"id"`
}

// startTwoFactor answers the request when a code is still needed.
func startTwoFactor(c *gin.Context, u *model.User) (waiting bool) {
	key, ch, url, err := service.AllService.TwoFactorService.BeginTwoFactor(u, twoFactorPanel)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "SystemError"))
		return true
	}
	if key == "" {
		return false
	}
	step := "verify"
	if ch.Secret != "" {
		step = "setup"
	}
	response.Success(c, gin.H{"two_factor": step, "challenge": key, "secret": ch.Secret, "url": url})
	return true
}

func signInToPanel(c *gin.Context, u *model.User, platform string) string {
	ut := service.AllService.UserService.Login(u, &model.LoginLog{
		UserId:   u.Id,
		Client:   model.LoginLogClientWebAdmin,
		Uuid:     "", //must be empty
		Ip:       c.ClientIP(),
		Type:     model.LoginLogTypeAccount,
		Platform: platform,
	})
	global.LoginLimiter.RemoveAttempts(c.ClientIP())
	return ut.Token
}

func recordWrongCode(c *gin.Context, err error) {
	if errors.Is(err, service.ErrTwoFactorCode) || errors.Is(err, service.ErrTwoFactorLocked) {
		global.LoginLimiter.RecordFailedAttempt(c.ClientIP())
		global.Logger.Warn(fmt.Sprintf("Login Fail: %s %s %s", "TwoFactorCode", c.RemoteIP(), c.ClientIP()))
	}
}

// TwoFactor finishes a sign-in with the code from the authenticator app.
func (ct *Login) TwoFactor(c *gin.Context) {
	if banned, _ := global.LoginLimiter.CheckSecurityStatus(c.ClientIP()); banned {
		response.Fail(c, 101, service.LoginBannedMessage)
		return
	}
	f := &twoFactorForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	u, recovery, err := service.AllService.TwoFactorService.FinishTwoFactor(f.Challenge, twoFactorPanel, f.Code)
	if err != nil {
		recordWrongCode(c, err)
		code := 101
		if errors.Is(err, service.ErrTwoFactorExpired) {
			code = 121
		}
		response.Fail(c, code, err.Error())
		return
	}
	token := signInToPanel(c, u, f.Platform)
	lp := loginPayload(u, token)
	lp.RecoveryCodes = recovery
	response.Success(c, lp)
}

func (ct *User) TwoFactorStatus(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	response.Success(c, gin.H{
		"enabled":       service.AllService.TwoFactorService.TwoFactorEnabled(u.Id),
		"required":      global.Config.App.RequireTwoFactor,
		"recovery_left": service.AllService.TwoFactorService.TwoFactorRecoveryLeft(u.Id),
	})
}

// confirmed reads the form and checks the signed-in user's own code.
func confirmed(c *gin.Context) (*twoFactorForm, *model.User) {
	f := &twoFactorForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return nil, nil
	}
	u := service.AllService.UserService.CurUser(c)
	if err := service.AllService.TwoFactorService.ConfirmTwoFactor(u.Id, f.Code); err != nil {
		recordWrongCode(c, err)
		response.Fail(c, 101, err.Error())
		return nil, nil
	}
	return f, u
}

func (ct *User) TwoFactorRecovery(c *gin.Context) {
	_, u := confirmed(c)
	if u == nil {
		return
	}
	codes, err := service.AllService.TwoFactorService.NewTwoFactorRecovery(u.Id)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, gin.H{"recovery_codes": codes})
}

func (ct *User) TwoFactorReset(c *gin.Context) {
	_, u := confirmed(c)
	if u == nil {
		return
	}
	if err := service.AllService.TwoFactorService.ResetTwoFactor(u); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}

func (ct *User) TwoFactorUsers(c *gin.Context) {
	response.Success(c, service.AllService.TwoFactorService.TwoFactorEnabledFor())
}

// TwoFactorResetUser lets an admin help someone who lost their phone. It asks for the admin's own code.
func (ct *User) TwoFactorResetUser(c *gin.Context) {
	f, admin := confirmed(c)
	if admin == nil {
		return
	}
	u := service.AllService.UserService.InfoById(f.Id)
	if u.Id == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
		return
	}
	if err := service.AllService.TwoFactorService.ResetTwoFactor(u); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	global.Logger.Warn(fmt.Sprintf("Two-factor reset: %s for %s from %s", admin.Username, u.Username, c.ClientIP()))
	response.Success(c, nil)
}
