package admin

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type Report struct{}

func (ct *Report) List(c *gin.Context) {
	from, err1 := strconv.ParseInt(c.Query("from"), 10, 64)
	to, err2 := strconv.ParseInt(c.Query("to"), 10, 64)
	if err1 != nil || err2 != nil || from < 0 || to <= from {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	list, err := service.AllService.ReportService.Supports(service.AllService.UserService.CurUser(c), from, to)
	if errors.Is(err, service.ErrReportMany) {
		response.Fail(c, 101, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, gin.H{"list": list})
}

func (ct *Report) Note(c *gin.Context) {
	f := struct {
		Ids  []uint `json:"ids"`
		Note string `json:"note"`
	}{}
	if err := c.ShouldBindJSON(&f); err != nil || len(f.Ids) == 0 || len(f.Ids) > 500 || len([]rune(f.Note)) > 500 {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if err := service.AllService.ReportService.SetNote(service.AllService.UserService.CurUser(c), f.Ids, f.Note); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}
