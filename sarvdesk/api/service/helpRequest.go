package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/utils"
)

const (
	requestsPerAddress = 5
	requestsPerHour    = 100
	// A whole office can share one address, so requests from the app are limited by device first.
	helpPerDevice  = 5
	helpPerAddress = 30
	// For each of the two kinds. Together fewer than SendAlert allows, so a flood cannot hide a security alert.
	requestMailsPerHour = 10
	requestsShown       = 200
	closedByCustomer    = "the customer"

	HelpWaiting = "waiting"
	HelpTaken   = "taken"
	HelpDone    = "done"
)

var (
	ErrRequestText = errors.New("message or contact is missing or too long")
	ErrRequestMany = errors.New("too many messages")
	requestDevice  = regexp.MustCompile(`^[0-9A-Za-z_-]{6,32}$`)
	requestLock    sync.Mutex
)

type HelpRequestService struct{}

func (s *HelpRequestService) AddHelpRequest(r *model.HelpRequest) error {
	r.Name, r.Contact, r.Message = strings.TrimSpace(r.Name), strings.TrimSpace(r.Contact), strings.TrimSpace(r.Message)
	if r.Contact == "" || r.Message == "" || utf8.RuneCountInString(r.Name) > 100 || utf8.RuneCountInString(r.Contact) > 200 || utf8.RuneCountInString(r.Message) > 2000 {
		return ErrRequestText
	}
	fromApp := r.Device != ""
	if fromApp && !requestDevice.MatchString(r.Device) {
		return ErrRequestText
	}
	requestLock.Lock()
	defer requestLock.Unlock()
	count := func(where string, args ...interface{}) (n int64) {
		q := DB.Model(&model.HelpRequest{}).Where("sent_at > ?", time.Now().Add(-time.Hour).Unix())
		if fromApp {
			q = q.Where("device <> ''")
		} else {
			q = q.Where("device = ''")
		}
		if where != "" {
			q = q.Where(where, args...)
		}
		q.Count(&n)
		return n
	}
	all, same := count(""), count("ip = ?", r.Ip)
	if all >= requestsPerHour || !fromApp && same >= requestsPerAddress ||
		fromApp && (same >= helpPerAddress || count("device = ? and ip = ?", r.Device, r.Ip) >= helpPerDevice) {
		return ErrRequestMany
	}
	r.At = time.Now().Unix()
	if fromApp {
		token, err := utils.RandomHex(24)
		if err != nil {
			return err
		}
		r.Token = token
	}
	if err := DB.Create(r).Error; err != nil {
		return err
	}
	if all < requestMailsPerHour {
		subject, device, next := "message from a customer", "", "Answer the customer yourself, then mark the message as done on the Messages page."
		if fromApp {
			subject, device, next = "help request from "+r.Contact, "Sarvdesk ID: "+r.Device+"\n", "Open the Messages page and choose I'll take it, so the customer and your colleagues know. Then call the customer for the password."
		}
		AllService.AlertService.SendAlert(fmt.Sprint("request:", r.Id), subject,
			fmt.Sprintf("Name: %s\nContact: %s\n%sAddress: %s\n\n%s\n\n%s", r.Name, r.Contact, device, r.Ip, r.Message, next))
	}
	return nil
}

func helpRequestByToken(token string) *model.HelpRequest {
	r := &model.HelpRequest{}
	if token != "" {
		DB.Where("token = ?", token).First(r)
	}
	return r
}

// HelpRequestState tells the app how its own request is going. A deleted request counts as done.
func (s *HelpRequestService) HelpRequestState(token string) string {
	r := helpRequestByToken(token)
	switch {
	case r.Id == 0 || r.DoneAt > 0:
		return HelpDone
	case r.TakenAt > 0:
		return HelpTaken
	}
	return HelpWaiting
}

func (s *HelpRequestService) CancelHelpRequest(token string) error {
	r := helpRequestByToken(token)
	if r.Id == 0 || r.DoneAt > 0 {
		return nil
	}
	return s.SetHelpRequestDone(r.Id, true, closedByCustomer)
}

// TakeHelpRequest reports false when somebody else was faster.
func (s *HelpRequestService) TakeHelpRequest(id uint, take bool, by string) (bool, error) {
	values := map[string]interface{}{"taken_at": time.Now().Unix(), "taken_by": by}
	q := DB.Model(&model.HelpRequest{}).Where("id = ? and done_at = 0", id)
	if take {
		q = q.Where("taken_at = 0")
	} else {
		values = map[string]interface{}{"taken_at": 0, "taken_by": ""}
	}
	res := q.Updates(values)
	return res.RowsAffected == 1, res.Error
}

func (s *HelpRequestService) HelpRequests() (list []*model.HelpRequest) {
	DB.Order("done_at > 0, id desc").Limit(requestsShown).Find(&list)
	return list
}

// OpenHelpRequests returns how many are open and the number of the newest one.
func (s *HelpRequestService) OpenHelpRequests() (open int64, newest uint) {
	DB.Model(&model.HelpRequest{}).Where("done_at = 0").Count(&open)
	r := &model.HelpRequest{}
	DB.Select("id").Where("done_at = 0").Order("id desc").Limit(1).Find(r)
	return open, r.Id
}

func (s *HelpRequestService) SetHelpRequestDone(id uint, done bool, by string) error {
	at := time.Now().Unix()
	if !done {
		at, by = 0, ""
	}
	return DB.Model(&model.HelpRequest{}).Where("id = ?", id).Updates(map[string]interface{}{"done_at": at, "done_by": by}).Error
}

func (s *HelpRequestService) DeleteHelpRequest(id uint) error {
	return DB.Delete(&model.HelpRequest{}, id).Error
}
