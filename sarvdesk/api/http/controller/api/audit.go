package api

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	request "github.com/lejianwen/rustdesk-api/v2/http/request/api"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
	"net/http"
	"strconv"
	"time"
)

type Audit struct {
}

// AuditConn
// @Tags 审计
// @Summary 审计连接
// @Description 审计连接
// @Accept  json
// @Produce  json
// @Param body body request.AuditConnForm true "审计连接"
// @Success 200 {string} string ""
// @Failure 500 {object} response.Response
// @Router /audit/conn [post]
func (a *Audit) AuditConn(c *gin.Context) {
	af := &request.AuditConnForm{}
	err := c.ShouldBindBodyWith(af, binding.JSON)
	if err != nil {
		response.Error(c, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	/*ttt := &gin.H{}
	c.ShouldBindBodyWith(ttt, binding.JSON)
	fmt.Println(ttt)*/
	ac := af.ToAuditConn()
	reports := service.AllService.ReportService
	if af.Action != "" || af.ConnId != 0 {
		// Only the computer itself reports its sessions.
		if p := service.AllService.PeerService.FindById(af.Id); p.RowId == 0 || !service.AllService.PeerService.Genuine(p, af.Uuid) {
			response.Success(c, "")
			return
		}
	}
	if af.Action == "" && af.ConnId == 0 && af.Note != "" {
		// A technician wrote a note during the session. Only the two apps know its session ID.
		reports.NoteFromSession(af.Id, ac.SessionId, af.Note)
	} else if af.Action == model.AuditActionNew {
		ac.Guid = reports.NewGuid()
		service.AllService.AuditService.CreateAuditConn(ac)
	} else if af.Action == model.AuditActionClose {
		ex := service.AllService.AuditService.InfoByPeerIdAndConnId(af.Id, af.ConnId)
		if ex.Id != 0 {
			ex.CloseTime = time.Now().Unix()
			service.AllService.AuditService.UpdateAuditConn(ex)
		}
	} else if af.Action == "" {
		ex := service.AllService.AuditService.InfoByPeerIdAndConnId(af.Id, af.ConnId)
		if ex.Id != 0 {
			up := &model.AuditConn{
				IdModel:   model.IdModel{Id: ex.Id},
				FromPeer:  ac.FromPeer,
				FromName:  ac.FromName,
				SessionId: ac.SessionId,
				Type:      ac.Type,
				UserId:    reports.Technician(af.Id, ac.FromPeer),
			}
			service.AllService.AuditService.UpdateAuditConn(up)
		}
	}
	response.Success(c, "")
}

// Active gives the technician's app the ID of its own running session, for the note at the end.
func (a *Audit) Active(c *gin.Context) {
	u := service.AllService.UserService.CurUser(c)
	kind, _ := strconv.Atoi(c.Query("conn_type"))
	c.JSON(http.StatusOK, service.AllService.ReportService.ActiveGuid(u.Id, c.Query("id"), c.Query("session_id"), kind))
}

// Note saves what the technician wrote when the session ended.
func (a *Audit) Note(c *gin.Context) {
	f := struct {
		Guid string `json:"guid"`
		Note string `json:"note"`
	}{}
	if err := c.ShouldBindJSON(&f); err != nil || f.Guid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ParamsError"})
		return
	}
	if !service.AllService.ReportService.NoteByGuid(service.AllService.UserService.CurUser(c).Id, f.Guid, f.Note) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

// AuditFile
// @Tags 审计
// @Summary 审计文件
// @Description 审计文件
// @Accept  json
// @Produce  json
// @Param body body request.AuditFileForm true "审计文件"
// @Success 200 {string} string ""
// @Failure 500 {object} response.Response
// @Router /audit/file [post]
func (a *Audit) AuditFile(c *gin.Context) {
	aff := &request.AuditFileForm{}
	err := c.ShouldBindBodyWith(aff, binding.JSON)
	if err != nil {
		response.Error(c, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	//ttt := &gin.H{}
	//c.ShouldBindBodyWith(ttt, binding.JSON)
	//fmt.Println(ttt)
	if p := service.AllService.PeerService.FindById(aff.Id); p.RowId == 0 || !service.AllService.PeerService.Genuine(p, aff.Uuid) {
		response.Success(c, "")
		return
	}
	af := aff.ToAuditFile()
	service.AllService.AuditService.CreateAuditFile(af)
	response.Success(c, "")
}
