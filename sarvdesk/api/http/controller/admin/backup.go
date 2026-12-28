package admin

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

const maxRestoreFile = 512 << 20

type Backup struct{}

func (ct *Backup) Detail(c *gin.Context) {
	b := service.AllService.BackupService.BackupSetting()
	response.Success(c, gin.H{
		"schedule": b.Schedule, "hour": b.Hour, "email": b.Email, "has_key": b.Key != "", "key_made_at": b.KeyMadeAt,
		"last_try": b.LastTry, "last_done": b.LastDone, "last_error": b.LastError,
		"mail_on": service.AllService.AlertService.MailSetting().Enabled,
		"list":    service.AllService.BackupService.Backups(),
	})
}

func (ct *Backup) Save(c *gin.Context) {
	f := &struct {
		Schedule string `json:"schedule"`
		Hour     int    `json:"hour"`
		Email    bool   `json:"email"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if err := service.AllService.BackupService.SaveBackupSchedule(f.Schedule, f.Hour, f.Email); err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, nil)
}

// NewKey asks for a code, because the key and a backup together open everything.
func (ct *Backup) NewKey(c *gin.Context) {
	_, u := confirmed(c)
	if u == nil {
		return
	}
	key, err := service.AllService.BackupService.NewBackupKey(u.Username, c.ClientIP())
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	response.Success(c, gin.H{"key": key})
}

func (ct *Backup) Run(c *gin.Context) {
	f := &struct {
		Email bool `json:"email"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	name, err := service.AllService.BackupService.MakeBackup(f.Email)
	if err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, gin.H{"name": name})
}

func (ct *Backup) Download(c *gin.Context) {
	name := c.Query("name")
	path := service.AllService.BackupService.BackupPath(name)
	if path == "" {
		response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.File(path)
}

// Upload checks a backup from another server and keeps it for the installer.
func (ct *Backup) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRestoreFile)
	h, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, 101, "Choose a backup file.")
		return
	}
	f, err := h.Open()
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err == nil {
		err = service.AllService.BackupService.SaveRestoreFile(data, c.PostForm("key"))
	}
	if err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, nil)
}
