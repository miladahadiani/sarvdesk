package model

// HelpRequest is a message that a customer sent without an account.
type HelpRequest struct {
	IdModel
	Name    string `json:"name" gorm:"default:'';not null;"`
	Contact string `json:"contact" gorm:"default:'';not null;"`
	Message string `json:"message" gorm:"type:text;"`
	Ip      string `json:"ip" gorm:"default:'';not null;"`
	At      int64  `json:"at" gorm:"column:sent_at;index;default:0;not null;"`
	DoneAt  int64  `json:"done_at" gorm:"default:0;not null;"`
	DoneBy  string `json:"done_by" gorm:"default:'';not null;"`
	TimeModel
}
