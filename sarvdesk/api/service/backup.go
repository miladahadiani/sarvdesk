package service

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/config"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/utils"
)

const (
	BackupOff    = "off"
	BackupDaily  = "daily"
	BackupWeekly = "weekly"

	backupDir    = "./data/backups"
	backupUpload = "./data/restore.sarvdesk"
	// The installer mounts the ID server's data here, read-only.
	backupServerDir = "./server-data"
	backupKeep      = 14
	// Mail servers commonly stop at 20 to 25 MB, and an attachment grows by a third on the way.
	backupMailLimit = 14 << 20
)

type BackupService struct{}

type BackupInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	At   int64  `json:"at"`
}

var backupLock sync.Mutex

func (s *BackupService) BackupSetting() *model.BackupSetting {
	b := &model.BackupSetting{Schedule: BackupOff, Hour: 3}
	DB.First(b)
	return b
}

func updateBackup(values map[string]interface{}) error {
	b := AllService.BackupService.BackupSetting()
	if b.Id == 0 {
		if err := DB.Create(b).Error; err != nil {
			return err
		}
	}
	return DB.Model(&model.BackupSetting{}).Where("id = ?", b.Id).Updates(values).Error
}

func (s *BackupService) SaveBackupSchedule(schedule string, hour int, email bool) error {
	if schedule != BackupOff && schedule != BackupDaily && schedule != BackupWeekly || hour < 0 || hour > 23 {
		return errors.New("Choose when to make backups.")
	}
	if schedule != BackupOff && s.BackupSetting().Key == "" {
		return errors.New("Make a backup key first.")
	}
	if email && !AllService.AlertService.MailSetting().Enabled {
		return errors.New("Turn on email alerts first. Backups go to the same addresses.")
	}
	return updateBackup(map[string]interface{}{"schedule": schedule, "hour": hour, "email": email})
}

// NewBackupKey replaces the key. Older backups still need the key they were made with.
func (s *BackupService) NewBackupKey(by, ip string) (string, error) {
	key, err := utils.NewBackupKey()
	if err != nil {
		return "", err
	}
	if err = updateBackup(map[string]interface{}{"backup_key": key, "key_made_at": time.Now().Unix()}); err != nil {
		return "", err
	}
	AllService.AlertService.SendAlert("backup-key", "new backup key", by+" made a new backup key from "+ip+". Backups from now on open only with the new key.")
	return key, nil
}

func (s *BackupService) Backups() []BackupInfo {
	list := []BackupInfo{}
	entries, _ := os.ReadDir(backupDir)
	for _, e := range entries {
		if i, err := e.Info(); err == nil && i.Mode().IsRegular() && strings.HasSuffix(e.Name(), ".sarvdesk") {
			list = append(list, BackupInfo{e.Name(), i.Size(), i.ModTime().Unix()})
		}
	}
	sort.Slice(list, func(a, b int) bool { return list[a].Name > list[b].Name })
	return list
}

// BackupPath returns the file only for a name that is in the list.
func (s *BackupService) BackupPath(name string) string {
	for _, b := range s.Backups() {
		if b.Name == name {
			return filepath.Join(backupDir, b.Name)
		}
	}
	return ""
}

// SaveRestoreFile keeps an uploaded backup until the installer restores it.
func (s *BackupService) SaveRestoreFile(data []byte, key string) error {
	files, err := utils.OpenBackup(data, key)
	if err != nil {
		return err
	}
	if err = checkBackup(files); err != nil {
		return err
	}
	return os.WriteFile(backupUpload, data, 0600)
}

func checkBackup(files []utils.BackupFile) error {
	have := map[string]bool{}
	for _, f := range files {
		have[f.Name] = len(f.Data) > 0
	}
	for _, need := range []string{"api/rustdeskapi.db", "server/id_ed25519", "server/id_ed25519.pub"} {
		if !have[need] {
			return errors.New("The backup is not complete: " + need + " is missing.")
		}
	}
	return nil
}

// copySqlite makes a clean copy of a database that another program is using.
func copySqlite(from, to string) error {
	var err error
	for try := 0; try < 5; try++ {
		if try > 0 {
			time.Sleep(time.Second)
		}
		work := to + ".work"
		for _, end := range []string{"-wal", ""} {
			var b []byte
			if b, err = os.ReadFile(from + end); err != nil && !(end != "" && os.IsNotExist(err)) {
				return err
			}
			if err = os.WriteFile(work+end, b, 0600); err != nil {
				return err
			}
		}
		if err = vacuumChecked(work, to); err == nil {
			return nil
		}
		_ = os.Remove(to)
	}
	return err
}

func vacuumChecked(from, to string) error {
	db, err := sql.Open("sqlite3", from)
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	if err = db.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New("the database copy is damaged: " + result)
	}
	_, err = db.Exec("VACUUM INTO ?", to)
	return err
}

func collectBackup() ([]utils.BackupFile, error) {
	if t := Config.Gorm.Type; t == config.TypeMysql || t == config.TypePostgresql {
		return nil, errors.New("Backups work only with the built-in database.")
	}
	tmp, err := os.MkdirTemp("", "backup")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	accounts := filepath.Join(tmp, "api.db")
	if err = DB.Exec("VACUUM INTO ?", accounts).Error; err != nil {
		return nil, err
	}
	files := []utils.BackupFile{{Name: "about.txt", Data: []byte("Made on " + time.Now().Format("2 January 2006 at 15:04 MST") + " by " + Config.Rustdesk.ApiServer + "\n")}}
	add := func(name, path string) error {
		b, err := os.ReadFile(path)
		if err == nil {
			files = append(files, utils.BackupFile{Name: name, Data: b})
		}
		return err
	}
	if err = add("api/rustdeskapi.db", accounts); err != nil {
		return nil, err
	}
	for _, name := range []string{"id_ed25519", "id_ed25519.pub"} {
		if err = add("server/"+name, filepath.Join(backupServerDir, name)); err != nil {
			return nil, fmt.Errorf("the server key could not be read: %w", err)
		}
	}
	devices := filepath.Join(backupServerDir, "db_v2.sqlite3")
	if _, err = os.Stat(devices); err == nil {
		clean := filepath.Join(tmp, "devices.db")
		if err = copySqlite(devices, clean); err != nil {
			return nil, fmt.Errorf("the device list could not be copied: %w", err)
		}
		if err = add("server/db_v2.sqlite3", clean); err != nil {
			return nil, err
		}
	}
	return files, checkBackup(files)
}

// MakeBackup writes an encrypted backup, reads it back, and emails it when asked to.
func (s *BackupService) MakeBackup(email bool) (name string, err error) {
	backupLock.Lock()
	defer backupLock.Unlock()
	now := time.Now()
	defer func() {
		values := map[string]interface{}{"last_try": now.Unix(), "last_error": ""}
		if name != "" {
			values["last_done"] = now.Unix()
		}
		if err != nil {
			values["last_error"] = err.Error()
			Logger.Error("Backup: ", err)
		}
		if e := updateBackup(values); e != nil {
			Logger.Error("Backup: ", e)
		}
	}()
	key := s.BackupSetting().Key
	if key == "" {
		return "", errors.New("Make a backup key first.")
	}
	files, err := collectBackup()
	if err != nil {
		return "", err
	}
	data, err := utils.SealBackup(files, key, now)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(backupDir, 0700); err != nil {
		return "", err
	}
	file := "sarvdesk-" + now.Format("20060102-150405") + ".sarvdesk"
	path := filepath.Join(backupDir, file)
	for _, e := os.Stat(path); e == nil; _, e = os.Stat(path) {
		// Two backups in one second must not replace each other.
		time.Sleep(time.Second)
		file = "sarvdesk-" + time.Now().Format("20060102-150405") + ".sarvdesk"
		path = filepath.Join(backupDir, file)
	}
	if err = os.WriteFile(path+".new", data, 0600); err != nil {
		return "", err
	}
	written, err := os.ReadFile(path + ".new")
	if err != nil {
		return "", err
	}
	if _, err = utils.OpenBackup(written, key); err != nil {
		return "", err
	}
	if err = os.Rename(path+".new", path); err != nil {
		return "", err
	}
	name = file
	for i, b := range s.Backups() {
		if i >= backupKeep {
			_ = os.Remove(filepath.Join(backupDir, b.Name))
		}
	}
	if email {
		err = s.emailBackup(name, data)
	}
	return name, err
}

func (s *BackupService) emailBackup(name string, data []byte) error {
	m := AllService.AlertService.MailSetting()
	if !m.Enabled {
		return errors.New("The backup was made but not emailed, because email alerts are off.")
	}
	server, err := mailServer(m)
	if err != nil {
		return err
	}
	text := "Your Sarvdesk backup is attached. It opens only with your backup key, so keep the key somewhere else than this mailbox."
	file := &utils.MailFile{Name: name, Data: data}
	if len(data) > backupMailLimit {
		text = fmt.Sprintf("Your Sarvdesk backup was made, but at %d MB it is too large to email. Download it from the Backup page.", len(data)>>20)
		file = nil
	}
	if err = server.SendFile("Sarvdesk: backup "+name, alertText(text), file); err != nil {
		return fmt.Errorf("The backup was made but not emailed: %w", err)
	}
	return nil
}

// lastBackupSlot is the latest planned time that has already passed.
func lastBackupSlot(schedule string, hour int, now time.Time) time.Time {
	slot := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
	if slot.After(now) {
		slot = slot.AddDate(0, 0, -1)
	}
	for schedule == BackupWeekly && slot.Weekday() != time.Sunday {
		slot = slot.AddDate(0, 0, -1)
	}
	return slot
}

// RunBackups makes the planned backups while the server runs, and catches up after it was off.
func (s *BackupService) RunBackups() {
	for ; ; time.Sleep(time.Minute) {
		b := s.BackupSetting()
		if b.Schedule == BackupOff || b.Key == "" || b.LastTry >= lastBackupSlot(b.Schedule, b.Hour, time.Now()).Unix() {
			continue
		}
		if _, err := s.MakeBackup(b.Email); err != nil {
			AllService.AlertService.SendAlert("backup-failed", "backup problem", "The planned backup did not finish: "+err.Error())
		}
	}
}
