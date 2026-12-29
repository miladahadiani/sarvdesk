package service

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/utils"
)

const (
	alertQuiet   = 15 * time.Minute
	alertPerHour = 30
	alertsKept   = 500
	alertsShown  = 30
)

// AlertService emails the owner about events that may need a person. It never delays a sign-in.
type AlertService struct{}

type alert struct{ key, subject, what, text string }

var alertState = struct {
	sync.Mutex
	start sync.Once
	queue chan alert
	last  map[string]time.Time
	hour  time.Time
	sent  int
}{queue: make(chan alert, 100), last: map[string]time.Time{}}

func (s *AlertService) MailSetting() *model.MailSetting {
	m := &model.MailSetting{}
	DB.First(m)
	return m
}

func mailServer(m *model.MailSetting) (*utils.MailServer, error) {
	to, err := utils.ParseMailList(m.To)
	if err != nil {
		return nil, err
	}
	server := &utils.MailServer{Host: m.Host, Port: m.Port, Security: m.Security, Username: m.Username, Password: m.Password, From: m.From, To: to}
	return server, server.Check()
}

// PrepareMailSetting fills in the stored password when none was typed. A stored password only goes
// to the server and account it was entered for, so nobody can have it sent somewhere else.
func (s *AlertService) PrepareMailSetting(m *model.MailSetting) error {
	old := s.MailSetting()
	m.Id = old.Id
	m.Host, m.Username = strings.TrimSpace(m.Host), strings.TrimSpace(m.Username)
	if m.Username == "" {
		m.Password = ""
	} else if m.Password == "" && old.Password != "" {
		if m.Host != old.Host || m.Port != old.Port || m.Username != old.Username || m.Security != old.Security {
			return errors.New("The mail server or account changed, so enter its password again.")
		}
		m.Password = old.Password
	}
	if !m.Enabled && m.Host == "" {
		return nil
	}
	_, err := mailServer(m)
	return err
}

func (s *AlertService) SaveMailSetting(m *model.MailSetting, by, ip string) error {
	old := s.MailSetting()
	if old.Enabled {
		// The previous recipients hear about it, in case someone else is turning alerts away from them.
		if server, err := mailServer(old); err == nil {
			go func() {
				if err := server.Send("Sarvdesk: email alert settings changed", alertText(fmt.Sprintf("%s changed the email alert settings from %s.", by, ip))); err != nil {
					Logger.Warn("Alert not sent: ", err)
				}
			}()
		}
	}
	if err := DB.Save(m).Error; err != nil {
		return err
	}
	storeAlert("email alert settings changed", fmt.Sprintf("%s changed the email alert settings from %s.", by, ip))
	return nil
}

func storeAlert(subject, text string) {
	a := &model.AlertLog{Subject: subject, Text: text, At: time.Now().Unix()}
	if err := DB.Create(a).Error; err != nil {
		Logger.Error("Alert not stored: ", err)
		return
	}
	if a.Id > alertsKept {
		DB.Where("id <= ?", a.Id-alertsKept).Delete(&model.AlertLog{})
	}
}

func (s *AlertService) RecentAlerts(all bool) (list []*model.AlertLog) {
	limit := alertsShown
	if all {
		limit = alertsKept
	}
	DB.Order("id desc").Limit(limit).Find(&list)
	return list
}

func (s *AlertService) NewestAlert() uint {
	a := &model.AlertLog{}
	DB.Select("id").Order("id desc").Limit(1).Find(a)
	return a.Id
}

func (s *AlertService) SendTestMail(m *model.MailSetting) error {
	server, err := mailServer(m)
	if err != nil {
		return err
	}
	return server.Send("Sarvdesk: test alert", alertText("Email alerts work. You will get a message like this when something needs your attention."))
}

func alertText(what string) string {
	return fmt.Sprintf("%s\n\nTime: %s\nServer: %s\n\nIf you did not expect this, open the admin panel and check Activity and Users.\n\n--\n© %d Sarvsepid Company. Sarvdesk is a product of Sarvsepid Company and is based on RustDesk.\nSource code: https://github.com/miladahadiani/sarvdesk\n",
		what, time.Now().Format("2 January 2006, 15:04 MST"), Config.Rustdesk.ApiServer, time.Now().Year())
}

// SendAlert queues a message for the panel and for email. Alerts with the same key are sent once every 15 minutes.
func (s *AlertService) SendAlert(key, subject, what string) {
	alertState.start.Do(func() { go sendAlerts() })
	alertState.Lock()
	defer alertState.Unlock()
	now := time.Now()
	for k, at := range alertState.last {
		if now.Sub(at) > alertQuiet {
			delete(alertState.last, k)
		}
	}
	if _, repeated := alertState.last[key]; repeated {
		return
	}
	alertState.last[key] = now
	if now.Sub(alertState.hour) > time.Hour {
		alertState.hour, alertState.sent = now, 0
	}
	alertState.sent++
	if alertState.sent > alertPerHour {
		return
	}
	text := what
	if alertState.sent == alertPerHour {
		text += "\n\nThis is the last alert for this hour, because there were many. Check the panel for the rest."
	}
	select {
	case alertState.queue <- alert{key, subject, what, alertText(text)}:
	default:
		Logger.Warn("Alert dropped, the queue is full: ", subject)
	}
}

func sendAlerts() {
	for a := range alertState.queue {
		// Messages from customers have their own page and popup.
		if !strings.HasPrefix(a.key, "request:") {
			storeAlert(a.subject, a.what)
		}
		m := AllService.AlertService.MailSetting()
		if !m.Enabled {
			continue
		}
		server, err := mailServer(m)
		if err == nil {
			err = server.Send("Sarvdesk: "+a.subject, a.text)
		}
		if err != nil {
			Logger.Error("Alert not sent: ", err)
		}
	}
}

// AlertNewAddress reports a panel sign-in from an address this user never used before.
func (s *AlertService) AlertNewAddress(u *model.User, ip string) {
	var before, here int64
	DB.Model(&model.LoginLog{}).Where("user_id = ? and client = ?", u.Id, model.LoginLogClientWebAdmin).Count(&before)
	DB.Model(&model.LoginLog{}).Where("user_id = ? and client = ? and ip = ?", u.Id, model.LoginLogClientWebAdmin, ip).Count(&here)
	if before > 0 && here == 0 {
		s.SendAlert("address:"+u.Username+ip, "new sign-in by "+u.Username, fmt.Sprintf("%s signed in to the admin panel from a new address: %s.", u.Username, ip))
	}
}
