package service

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/lejianwen/rustdesk-api/v2/model"
)

const (
	requestsPerAddress = 5
	requestsPerHour    = 100
	// Fewer emails than SendAlert allows, so a flood cannot hide a security alert.
	requestMailsPerHour = 10
	requestsShown       = 200
)

var (
	ErrRequestText = errors.New("message or contact is missing or too long")
	ErrRequestMany = errors.New("too many messages")
	requestLock    sync.Mutex
)

type HelpRequestService struct{}

func (s *HelpRequestService) AddHelpRequest(r *model.HelpRequest) error {
	r.Name, r.Contact, r.Message = strings.TrimSpace(r.Name), strings.TrimSpace(r.Contact), strings.TrimSpace(r.Message)
	if r.Contact == "" || r.Message == "" || utf8.RuneCountInString(r.Name) > 100 || utf8.RuneCountInString(r.Contact) > 200 || utf8.RuneCountInString(r.Message) > 2000 {
		return ErrRequestText
	}
	requestLock.Lock()
	defer requestLock.Unlock()
	hourAgo := time.Now().Add(-time.Hour).Unix()
	var all, same int64
	DB.Model(&model.HelpRequest{}).Where("sent_at > ?", hourAgo).Count(&all)
	DB.Model(&model.HelpRequest{}).Where("sent_at > ? and ip = ?", hourAgo, r.Ip).Count(&same)
	if all >= requestsPerHour || same >= requestsPerAddress {
		return ErrRequestMany
	}
	r.At = time.Now().Unix()
	if err := DB.Create(r).Error; err != nil {
		return err
	}
	if all < requestMailsPerHour {
		AllService.AlertService.SendAlert(fmt.Sprint("request:", r.Id), "message from a customer",
			fmt.Sprintf("Name: %s\nContact: %s\nAddress: %s\n\n%s\n\nAnswer the customer yourself, then mark the message as done on the Messages page.", r.Name, r.Contact, r.Ip, r.Message))
	}
	return nil
}

func (s *HelpRequestService) HelpRequests() (list []*model.HelpRequest) {
	DB.Order("done_at > 0, id desc").Limit(requestsShown).Find(&list)
	return list
}

func (s *HelpRequestService) OpenHelpRequests() (n int64) {
	DB.Model(&model.HelpRequest{}).Where("done_at = 0").Count(&n)
	return n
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
