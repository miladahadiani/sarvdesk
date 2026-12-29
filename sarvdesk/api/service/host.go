package service

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/utils"
)

const (
	hostAsk    = "./host/ask/request"
	hostStatus = "./host/state/status.json"
	hostLog    = "./host/state/log.txt"
	hostLogMax = 20000
)

var hostTime = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type HostTask struct {
	Id       string `json:"id"`
	Action   string `json:"action"`
	Phase    string `json:"phase"`
	Started  int64  `json:"started"`
	Finished int64  `json:"finished"`
}

type HostUpdates struct {
	At      int64 `json:"at"`
	Waiting []struct {
		Name     string `json:"name"`
		From     string `json:"from"`
		To       string `json:"to"`
		Security bool   `json:"security"`
	} `json:"waiting"`
	Auto          bool      `json:"auto"`
	RestartAt     string    `json:"restart_at"`
	RestartNeeded bool      `json:"restart_needed"`
	Checked       int64     `json:"checked"`
	AutoRan       int64     `json:"auto_ran"`
	Task          *HostTask `json:"task"`
	Log           string    `json:"log"`
	Queued        bool      `json:"queued"`
}

// HostService leaves requests for sarvdesk-host, the small root program outside this container.
type HostService struct{}

func (s *HostService) HostUpdates() *HostUpdates {
	b, err := os.ReadFile(hostStatus)
	u := &HostUpdates{}
	if err != nil || json.Unmarshal(b, u) != nil {
		return nil
	}
	if b, err = os.ReadFile(hostLog); err == nil {
		u.Log = string(b[max(0, len(b)-hostLogMax):])
	}
	_, err = os.Lstat(hostAsk)
	u.Queued = err == nil
	return u
}

func (s *HostService) AskHost(action string, auto bool, restartAt, by, ip string) error {
	u := s.HostUpdates()
	if u == nil {
		return errors.New("Ubuntu updates are not set up on this server. Run install-server.sh again.")
	}
	if u.Queued || u.Task != nil && u.Task.Phase == "running" {
		return errors.New("The server is still busy with the last request.")
	}
	id, err := utils.RandomHex(8)
	if err != nil {
		return err
	}
	request := action + " " + id
	switch action {
	case "check":
	case "update":
		AllService.AlertService.SendAlert("host:"+id, "Ubuntu updates started", by+" started the Ubuntu updates from "+ip+".")
	case "restart":
		AllService.AlertService.SendAlert("host:"+id, "server restart", by+" restarted the server from "+ip+".")
	case "settings":
		if !hostTime.MatchString(restartAt) {
			return errors.New("Choose a time for the restart.")
		}
		state := "off"
		if auto {
			state = "on"
		}
		request += " " + state + " " + restartAt
		AllService.AlertService.SendAlert("host:"+id, "Ubuntu update settings changed", by+" changed the Ubuntu update settings from "+ip+".")
	default:
		return errors.New("ParamsError")
	}
	if err = os.WriteFile(hostAsk+".new", []byte(request+"\n"), 0600); err != nil {
		return err
	}
	return os.Rename(hostAsk+".new", hostAsk)
}

// watchHost reports updates that failed. It returns the last task that it knows.
func watchHost(known string, first bool) string {
	u := AllService.HostService.HostUpdates()
	if u == nil || u.Task == nil || u.Task.Phase == "running" {
		return known
	}
	if u.Task.Id != known && !first && u.Task.Phase == "failed" && time.Since(time.Unix(u.Task.Finished, 0)) < 24*time.Hour {
		AllService.AlertService.SendAlert("host-failed:"+u.Task.Id, "Ubuntu update problem", "An Ubuntu update task did not finish. Open Ubuntu updates to see the log.")
	}
	return u.Task.Id
}
