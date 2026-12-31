package admin

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type Place struct{}

func (ct *Place) Online(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	list, err := service.AllService.PlaceService.Online(u)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, gin.H{"list": list, "can_place": service.AllService.UserService.IsAdmin(u)})
}

func (ct *Place) Group(c *gin.Context) {
	f := &struct {
		Id   uint    `json:"id" binding:"required"`
		Name string  `json:"name"`
		Lat  float64 `json:"lat"`
		Lon  float64 `json:"lon"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	err := service.AllService.PlaceService.SetGroupPlace(f.Id, f.Name, f.Lat, f.Lon)
	if errors.Is(err, service.ErrPlace) {
		response.Fail(c, 101, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}
