package admin

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/controller/web"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

const maxAppFile = 300 << 20

type Apps struct{}

func (ct *Apps) List(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	response.Success(c, gin.H{"list": service.AllService.AppFileService.AppFiles(), "can_change": service.AllService.UserService.IsAdmin(u)})
}

func (ct *Apps) File(c *gin.Context) {
	if !web.SendApp(c, c.Query("edition")) {
		response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
	}
}

// Upload asks for a code, because customers run whatever is uploaded here.
func (ct *Apps) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAppFile)
	h, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, 101, "Choose an app file of at most 300 MB.")
		return
	}
	u := service.AllService.UserService.CurUser(c)
	if err = service.AllService.TwoFactorService.ConfirmTwoFactor(u.Id, c.PostForm("code")); err != nil {
		recordWrongCode(c, err)
		response.Fail(c, 101, err.Error())
		return
	}
	f, err := h.Open()
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	defer f.Close()
	a, err := service.AllService.AppFileService.SaveAppFile(c.PostForm("edition"), strings.TrimSpace(c.PostForm("version")), u.Username, c.ClientIP(), f, h.Size)
	if err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, a)
}

func (ct *Apps) Delete(c *gin.Context) {
	f := &struct {
		Edition string `json:"edition"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if err := service.AllService.AppFileService.DeleteAppFile(f.Edition); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}
