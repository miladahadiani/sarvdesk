package admin

import (
	"errors"
	"regexp"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type Access struct{}

var computerId = regexp.MustCompile(`^[0-9A-Za-z_-]{1,64}$`)

func (ct *Access) State(c *gin.Context) {
	s := service.AllService.AccessService
	computers, err := s.Computers()
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	set := s.Setting()
	response.Success(c, gin.H{"list_on": set.ListOn, "known_only": set.KnownOnly, "open_until": set.OpenUntil,
		"addresses": s.Addresses(), "computers": computers, "decided": s.Decided(), "my_ip": c.ClientIP()})
}

func accessAnswer(c *gin.Context, err error) {
	for _, known := range []error{service.ErrAddress, service.ErrAddressName, service.ErrAddressSame, service.ErrAddressMany, service.ErrAddressNone, service.ErrAddressLast} {
		if errors.Is(err, known) {
			response.Fail(c, 101, known.Error())
			return
		}
	}
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, nil)
}

func accessForm[T any](c *gin.Context, valid func(f *T) bool, do func(f *T, by string) error) {
	f := new(T)
	if err := c.ShouldBindJSON(f); err != nil || !valid(f) {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	accessAnswer(c, do(f, service.AllService.UserService.CurUser(c).Username))
}

type accessRulesForm struct {
	ListOn    *bool `json:"list_on"`
	KnownOnly *bool `json:"known_only"`
}

func (ct *Access) Rules(c *gin.Context) {
	accessForm(c, func(f *accessRulesForm) bool { return f.ListOn != nil && f.KnownOnly != nil }, func(f *accessRulesForm, by string) error {
		return service.AllService.AccessService.SetRules(*f.ListOn, *f.KnownOnly, by, c.ClientIP())
	})
}

type accessOpenForm struct {
	Hours int `json:"hours"`
}

func (ct *Access) Open(c *gin.Context) {
	accessForm(c, func(f *accessOpenForm) bool { return f.Hours >= 0 && f.Hours <= 7*24 }, func(f *accessOpenForm, by string) error {
		return service.AllService.AccessService.Open(f.Hours, by, c.ClientIP())
	})
}

type accessAddressForm struct {
	Id    uint   `json:"id"`
	Name  string `json:"name"`
	Range string `json:"range"`
}

func (ct *Access) SaveAddress(c *gin.Context) {
	accessForm(c, func(f *accessAddressForm) bool { return true }, func(f *accessAddressForm, by string) error {
		return service.AllService.AccessService.SaveAddress(f.Id, f.Name, f.Range, by)
	})
}

func (ct *Access) DeleteAddress(c *gin.Context) {
	accessForm(c, func(f *accessAddressForm) bool { return f.Id > 0 }, func(f *accessAddressForm, _ string) error {
		return service.AllService.AccessService.DeleteAddress(f.Id)
	})
}

type accessComputerForm struct {
	Ids   []string `json:"ids"`
	State string   `json:"state"`
}

func (ct *Access) Decide(c *gin.Context) {
	accessForm(c, func(f *accessComputerForm) bool {
		return len(f.Ids) > 0 && len(f.Ids) <= 1000 && slices.Contains([]string{"", model.AccessBlocked, model.AccessAllowed}, f.State) &&
			!slices.ContainsFunc(f.Ids, func(id string) bool { return !computerId.MatchString(id) })
	}, func(f *accessComputerForm, by string) error {
		return service.AllService.AccessService.Decide(f.Ids, f.State, by)
	})
}
