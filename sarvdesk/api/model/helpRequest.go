package model

import "gorm.io/gorm"

// HelpRequest is what a customer sent without an account, from the download page or from the app.
// Only requests from the app have a device.
type HelpRequest struct {
	IdModel
	Name    string `json:"name" gorm:"default:'';not null;"`
	Contact string `json:"contact" gorm:"default:'';not null;"`
	Message string `json:"message" gorm:"type:text;"`
	Device  string `json:"device" gorm:"index;size:32;default:'';not null;"`
	Token   string `json:"-" gorm:"index;size:64;default:'';not null;"`
	TakenAt int64  `json:"taken_at" gorm:"default:0;not null;"`
	TakenBy string `json:"taken_by" gorm:"default:'';not null;"`
	Ip      string `json:"ip" gorm:"default:'';not null;"`
	At      int64  `json:"at" gorm:"column:sent_at;index;default:0;not null;"`
	DoneAt  int64  `json:"done_at" gorm:"default:0;not null;"`
	DoneBy  string `json:"done_by" gorm:"default:'';not null;"`

	Number  uint         `json:"number" gorm:"-"`
	Replies []*HelpReply `json:"replies" gorm:"-"`
	// The one-time password of the Support app while it is open, never stored.
	Password string `json:"password" gorm:"-"`
	TimeModel
}

// AfterFind gives the ticket the number that people see.
func (r *HelpRequest) AfterFind(*gorm.DB) error {
	r.Number = 1000 + r.Id
	r.Replies = []*HelpReply{}
	return nil
}

// HelpReply is one message under a help request. Without a name it is from the customer.
type HelpReply struct {
	IdModel
	RequestId uint   `json:"-" gorm:"index;default:0;not null;"`
	By        string `json:"by" gorm:"column:written_by;default:'';not null;"`
	Text      string `json:"text" gorm:"type:text;"`
	At        int64  `json:"at" gorm:"column:sent_at;index;default:0;not null;"`
	TimeModel
}
