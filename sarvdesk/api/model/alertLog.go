package model

// AlertLog is an alert as the panel shows it, whether or not it was also emailed.
type AlertLog struct {
	IdModel
	Subject string `json:"subject" gorm:"default:'';not null;"`
	Text    string `json:"text" gorm:"type:text;"`
	At      int64  `json:"at" gorm:"column:sent_at;default:0;not null;"`
	TimeModel
}
