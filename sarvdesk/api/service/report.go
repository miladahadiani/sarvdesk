package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/gorm"
)

const (
	noteLength = 500
	reportMost = 20000
	// Connections of the same technician to the same computer within ten minutes are one support.
	supportGap = 600
	ticketDays = 3 * 86400
)

var ErrReportMany = errors.New("There are too many sessions in this period. Choose a shorter one.")

// ReportService turns the list of connections into supports: who helped whom, for how long, and with what.
type ReportService struct{}

type Support struct {
	Ids      []uint `json:"ids"`
	At       int64  `json:"at"`
	End      int64  `json:"end"`
	Seconds  int64  `json:"seconds"`
	Ended    bool   `json:"ended"`
	Computer string `json:"computer"`
	Name     string `json:"name"`
	GroupId  uint   `json:"group_id"`
	Group    string `json:"group"`
	UserId   uint   `json:"user_id"`
	User     string `json:"user"`
	Kinds    []int  `json:"kinds"`
	Note     string `json:"note"`
	Ticket   uint   `json:"ticket"`
	Asked    string `json:"asked"`
	// Whether this user may write the note: an admin, or the technician who gave the support.
	CanEdit bool `json:"can_edit"`
}

type allowedUser struct {
	user uint
	at   time.Time
}

var (
	allowedLock sync.Mutex
	allowed     = map[string]allowedUser{}
)

// Allowed remembers for two minutes which technician the server just let through to a computer.
func (rs *ReportService) Allowed(user uint, computer string) {
	allowedLock.Lock()
	defer allowedLock.Unlock()
	for k, v := range allowed {
		if time.Since(v.at) > 2*time.Minute {
			delete(allowed, k)
		}
	}
	allowed[computer] = allowedUser{user, time.Now()}
}

// Technician finds the account behind a session that just started.
func (rs *ReportService) Technician(computer, from string) uint {
	allowedLock.Lock()
	a, ok := allowed[computer]
	allowedLock.Unlock()
	if ok && time.Since(a.at) <= 2*time.Minute {
		return a.user
	}
	if from == "" {
		return 0
	}
	return AllService.PeerService.FindById(from).UserId
}

func (rs *ReportService) NewGuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func cleanNote(s string) string {
	r := []rune(strings.TrimSpace(strings.ReplaceAll(s, "\r", "")))
	return string(r[:min(len(r), noteLength)])
}

func (rs *ReportService) recent(computer, session string) *gorm.DB {
	return DB.Where("peer_id = ? and session_id = ? and created_at > ?", computer, session, time.Now().Add(-48*time.Hour)).Order("id desc")
}

// ActiveGuid finds the running session of this technician.
func (rs *ReportService) ActiveGuid(user uint, computer, session string, kind int) string {
	if computer == "" || session == "" || session == "0" {
		return ""
	}
	a := &model.AuditConn{}
	rs.recent(computer, session).Where("type = ? and close_time = 0 and user_id in ?", kind, []uint{0, user}).Limit(1).Find(a)
	if a.Id == 0 {
		return ""
	}
	if a.UserId == 0 {
		DB.Model(a).Update("user_id", user)
	}
	return a.Guid
}

func (rs *ReportService) NoteByGuid(user uint, guid, note string) bool {
	res := DB.Model(&model.AuditConn{}).Where("guid = ? and user_id = ?", guid, user).Update("note", cleanNote(note))
	return res.Error == nil && res.RowsAffected > 0
}

func (rs *ReportService) NoteFromSession(computer, session, note string) {
	if computer == "" || session == "" || session == "0" {
		return
	}
	a := &model.AuditConn{}
	rs.recent(computer, session).Limit(1).Find(a)
	if a.Id != 0 {
		DB.Model(a).Update("note", cleanNote(note))
	}
}

// own limits a technician to their own sessions, for writing. Admins may change all of them.
func (rs *ReportService) own(tx *gorm.DB, u *model.User) *gorm.DB {
	if AllService.UserService.IsAdmin(u) {
		return tx
	}
	mine := DB.Model(&model.Peer{}).Select("id").Where("user_id = ?", u.Id)
	return tx.Where("(user_id = ? or user_id = 0 and from_peer in (?))", u.Id, mine)
}

// SetNote saves the note of one support, which can have more than one connection.
func (rs *ReportService) SetNote(u *model.User, ids []uint, note string) error {
	var found []uint
	if err := AllService.PeerService.Openable(rs.own(DB.Model(&model.AuditConn{}), u), "peer_id", u).Where("id in ?", ids).Order("id").Pluck("id", &found).Error; err != nil {
		return err
	}
	if len(found) == 0 || len(found) != len(ids) {
		return gorm.ErrRecordNotFound
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AuditConn{}).Where("id in ?", found).Update("note", "").Error; err != nil {
			return err
		}
		return tx.Model(&model.AuditConn{}).Where("id = ?", found[0]).Update("note", cleanNote(note)).Error
	})
}

// Supports lists the supports that started between two times, the newest first. A technician gets those of
// the computers in their own groups, also when a colleague helped.
func (rs *ReportService) Supports(u *model.User, from, to int64) ([]*Support, error) {
	var rows []*model.AuditConn
	err := AllService.PeerService.Openable(DB.Model(&model.AuditConn{}), "peer_id", u).Where("from_peer <> '' and created_at >= ? and created_at < ?", time.Unix(from, 0), time.Unix(to, 0)).
		Order("id").Limit(reportMost + 1).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) > reportMost {
		return nil, ErrReportMany
	}
	var peers []*model.Peer
	var groups []*model.DeviceGroup
	var users []*model.User
	var asked []*model.HelpRequest
	for _, q := range []error{
		DB.Select("id", "hostname", "alias", "group_id", "user_id").Order("row_id").Find(&peers).Error,
		DB.Find(&groups).Error,
		DB.Select("id", "username", "nickname").Find(&users).Error,
		DB.Where("device <> '' and sent_at >= ? and sent_at < ?", from-ticketDays, to+supportGap).Order("sent_at desc").Find(&asked).Error,
	} {
		if q != nil {
			return nil, q
		}
	}
	peerBy, groupBy, userBy, askedBy := map[string]*model.Peer{}, map[uint]string{}, map[uint]string{}, map[string][]*model.HelpRequest{}
	for _, p := range peers {
		peerBy[p.Id] = p
	}
	for _, g := range groups {
		groupBy[g.Id] = g.Name
	}
	for _, v := range users {
		userBy[v.Id] = v.Username
		if v.Nickname != "" {
			userBy[v.Id] = v.Nickname
		}
	}
	for _, h := range asked {
		askedBy[h.Device] = append(askedBy[h.Device], h)
	}

	admin := AllService.UserService.IsAdmin(u)
	list := []*Support{}
	last := map[string]*Support{}
	for _, r := range rows {
		start := time.Time(r.CreatedAt).Unix()
		end := max(start, r.CloseTime)
		who := r.UserId
		if p := peerBy[r.FromPeer]; who == 0 && p != nil {
			who = p.UserId
		}
		name := userBy[who]
		if name == "" {
			name = r.FromName
		}
		if name == "" {
			name = r.FromPeer
		}
		key := r.PeerId + "\n" + name
		s := last[key]
		if s == nil || start > s.End+supportGap {
			s = &Support{At: start, End: start, Ended: true, Computer: r.PeerId, UserId: who, User: name, Kinds: []int{}, CanEdit: admin || who == u.Id}
			if p := peerBy[r.PeerId]; p != nil {
				s.Name, s.GroupId, s.Group = p.Alias, p.GroupId, groupBy[p.GroupId]
				if s.Name == "" {
					s.Name = p.Hostname
				}
			}
			for _, h := range askedBy[r.PeerId] {
				if h.At <= start+supportGap && h.At >= start-ticketDays && (h.DoneAt == 0 || h.DoneAt >= start) {
					s.Ticket, s.Asked = h.Number, h.Message
					break
				}
			}
			last[key] = s
			list = append(list, s)
		}
		s.Ids = append(s.Ids, r.Id)
		// Time that two connections share counts once.
		s.Seconds += max(0, end-max(start, s.End))
		s.End = max(s.End, end)
		s.Ended = s.Ended && r.CloseTime != 0
		if !slices.Contains(s.Kinds, r.Type) {
			s.Kinds = append(s.Kinds, r.Type)
		}
		if r.Note != "" && !strings.Contains(s.Note, r.Note) {
			s.Note = strings.TrimSpace(s.Note + "\n" + r.Note)
		}
	}
	slices.Reverse(list)
	return list, nil
}
