package service

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/utils"
	"gorm.io/gorm"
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
	repliesPerHour      = 20
	replyMailsPerHour   = 5
	closedByCustomer    = "the customer"

	HelpWaiting = "waiting"
	HelpTaken   = "taken"
	HelpDone    = "done"
)

var (
	ErrRequestText = errors.New("message or contact is missing or too long")
	ErrRequestMany = errors.New("too many messages")
	ErrRequestGone = errors.New("this ticket does not exist")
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

// CustomerTicket is what the app shows of its own request. A deleted one counts as done, without a number.
type CustomerTicket struct {
	Token   string             `json:"token,omitempty"`
	State   string             `json:"state"`
	Number  uint               `json:"number"`
	Message string             `json:"message"`
	At      int64              `json:"at"`
	Replies []*model.HelpReply `json:"replies"`
}

func (s *HelpRequestService) CustomerTicket(token string) *CustomerTicket {
	r := helpRequestByToken(token)
	if r.Id == 0 {
		return &CustomerTicket{State: HelpDone, Replies: []*model.HelpReply{}}
	}
	addReplies([]*model.HelpRequest{r})
	// Usernames are for signing in, so customers do not get to see them.
	for _, p := range r.Replies {
		if p.By != "" {
			p.By = "technician"
		}
	}
	return &CustomerTicket{State: helpRequestState(r), Number: r.Number, Message: r.Message, At: r.At, Replies: r.Replies}
}

func addReplies(list []*model.HelpRequest) {
	byId, ids := map[uint]*model.HelpRequest{}, []uint{}
	for _, r := range list {
		byId[r.Id], ids = r, append(ids, r.Id)
	}
	var replies []*model.HelpReply
	DB.Where("request_id in ?", ids).Order("id").Find(&replies)
	for _, p := range replies {
		byId[p.RequestId].Replies = append(byId[p.RequestId].Replies, p)
	}
}

func replyText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > 2000 {
		return "", ErrRequestText
	}
	return text, nil
}

// ReplyAsCustomer adds the customer's words, and opens a closed ticket again.
func (s *HelpRequestService) ReplyAsCustomer(token, text string) error {
	text, err := replyText(text)
	if err != nil {
		return err
	}
	requestLock.Lock()
	defer requestLock.Unlock()
	r := helpRequestByToken(token)
	if r.Id == 0 {
		return ErrRequestGone
	}
	hour := time.Now().Add(-time.Hour).Unix()
	var same, all int64
	DB.Model(&model.HelpReply{}).Where("written_by = '' and sent_at > ? and request_id = ?", hour, r.Id).Count(&same)
	DB.Model(&model.HelpReply{}).Where("written_by = '' and sent_at > ?", hour).Count(&all)
	if same >= repliesPerHour || all >= requestsPerHour*2 {
		return ErrRequestMany
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&model.HelpReply{RequestId: r.Id, Text: text, At: time.Now().Unix()}).Error; err != nil {
			return err
		}
		return tx.Model(&model.HelpRequest{}).Where("id = ? and done_at > 0", r.Id).
			Updates(map[string]interface{}{"done_at": 0, "done_by": "", "taken_at": 0, "taken_by": ""}).Error
	})
	if err == nil && all < replyMailsPerHour {
		AllService.AlertService.SendAlert(fmt.Sprint("request:reply:", r.Id), fmt.Sprintf("answer in ticket #%d", r.Number),
			fmt.Sprintf("Name: %s\nContact: %s\nSarvdesk ID: %s\n\n%s\n\nAnswer on the Messages page. The customer sees it in the app.", r.Name, r.Contact, r.Device, text))
	}
	return err
}

// ReplyAsTechnician answers in the app, so it is only for requests from there. Whoever answers first takes the ticket.
func (s *HelpRequestService) ReplyAsTechnician(id uint, text, by string) error {
	text, err := replyText(text)
	if err != nil {
		return err
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		r := &model.HelpRequest{}
		tx.Where("id = ? and device <> ''", id).First(r)
		if r.Id == 0 {
			return ErrRequestGone
		}
		if err := tx.Create(&model.HelpReply{RequestId: r.Id, By: by, Text: text, At: time.Now().Unix()}).Error; err != nil {
			return err
		}
		return tx.Model(&model.HelpRequest{}).Where("id = ? and taken_at = 0 and done_at = 0", id).
			Updates(map[string]interface{}{"taken_at": time.Now().Unix(), "taken_by": by}).Error
	})
}

func helpRequestState(r *model.HelpRequest) string {
	switch {
	case r.DoneAt > 0:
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

// visibleTo limits a technician to requests from computers they may open, by the rule of MayConnect.
// Messages from the download page belong to no computer, so they are for admins only.
func visibleTo(u *model.User) *gorm.DB {
	q := DB.Model(&model.HelpRequest{})
	if AllService.UserService.IsAdmin(u) {
		return q
	}
	q = q.Where("device <> ''")
	if u.Limited != nil && !*u.Limited {
		return q
	}
	if len(u.AccessGroups) == 0 {
		return q.Where("1 = 0")
	}
	peers := func() *gorm.DB { return DB.Model(&model.Peer{}).Select("id").Where("group_id > 0") }
	q = q.Where("device not in (?)", peers().Where("group_id not in ?", u.AccessGroups))
	if !slices.Contains(u.AccessGroups, 0) {
		q = q.Where("device in (?)", peers().Where("group_id in ?", u.AccessGroups))
	}
	return q
}

// MaySee tells whether this user may read and answer this request.
func (s *HelpRequestService) MaySee(u *model.User, id uint) bool {
	var n int64
	return visibleTo(u).Where("id = ?", id).Count(&n).Error == nil && n == 1
}

func (s *HelpRequestService) HelpRequests(u *model.User) (list []*model.HelpRequest) {
	visibleTo(u).Order("done_at > 0, id desc").Limit(requestsShown).Find(&list)
	addReplies(list)
	return list
}

// NewestCustomerReply returns the id of the last thing a customer added to a ticket.
func (s *HelpRequestService) NewestCustomerReply(u *model.User) uint {
	p := &model.HelpReply{}
	DB.Select("id").Where("written_by = '' and request_id in (?)", visibleTo(u).Select("id")).Order("id desc").Limit(1).Find(p)
	return p.Id
}

// OpenHelpRequests returns how many are open and the number of the newest one.
func (s *HelpRequestService) OpenHelpRequests(u *model.User) (open int64, newest uint) {
	visibleTo(u).Where("done_at = 0").Count(&open)
	r := &model.HelpRequest{}
	visibleTo(u).Select("id").Where("done_at = 0").Order("id desc").Limit(1).Find(r)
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
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("request_id = ?", id).Delete(&model.HelpReply{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.HelpRequest{}, id).Error
	})
}

// Book is an address book that a user can write in.
type Book struct {
	Id    uint   `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

// Books returns the shared books this user can write in. Their own book has the number 0 and is not in the list.
func (s *HelpRequestService) Books(u *model.User) ([]*Book, error) {
	var all []*model.AddressBookCollection
	if err := DB.Order("name, id").Find(&all).Error; err != nil {
		return nil, err
	}
	res := []*Book{}
	for _, c := range all {
		if AllService.UserService.IsAdmin(u) || AllService.AddressBookService.CheckUserWritePrivilege(u, c.UserId, c.Id) {
			res = append(res, &Book{c.Id, c.Name, AllService.UserService.InfoById(c.UserId).Username})
		}
	}
	return res, nil
}

// ToBook writes a customer's name and contact at their computer in an address book. What is there already stays.
func (s *HelpRequestService) ToBook(u *model.User, book uint, computer, name, note string) error {
	name, note = strings.TrimSpace(name), strings.TrimSpace(note)
	if !requestDevice.MatchString(computer) || utf8.RuneCountInString(name) > 100 || utf8.RuneCountInString(note) > 300 {
		return ErrRequestText
	}
	owner := u.Id
	if book > 0 {
		c := AllService.AddressBookService.CollectionInfoById(book)
		if c.Id == 0 || !AllService.UserService.IsAdmin(u) && !AllService.AddressBookService.CheckUserWritePrivilege(u, c.UserId, c.Id) {
			return ErrRequestGone
		}
		owner = c.UserId
	}
	requestLock.Lock()
	defer requestLock.Unlock()
	old := AllService.AddressBookService.InfoByUserIdAndIdAndCid(owner, computer, book)
	if old.RowId == 0 {
		a := &model.AddressBook{Id: computer, Tags: []byte("[]")}
		// The details of a computer that this user may not open stay unknown to them.
		if p := AllService.PeerService.FindById(computer); p.RowId > 0 && AllService.PeerService.MayConnect(u, computer) {
			a = AllService.AddressBookService.FromPeer(p)
			a.Tags = []byte("[]")
		}
		a.UserId, a.CollectionId, a.Alias, a.Note = owner, book, name, note
		return AllService.AddressBookService.Create(a)
	}
	values := map[string]interface{}{}
	if name != "" {
		values["alias"] = name
	}
	if note != "" && !strings.Contains(old.Note, note) {
		joined := strings.TrimSpace(old.Note + "\n" + note)
		if utf8.RuneCountInString(joined) > 500 {
			return ErrRequestText
		}
		values["note"] = joined
	}
	if len(values) == 0 {
		return nil
	}
	return AllService.AddressBookService.UpdateByMap(old, values)
}
