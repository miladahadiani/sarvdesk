package model

// MailSetting is the single row that says where alerts go and which mail server sends them.
type MailSetting struct {
	IdModel
	Enabled  bool   `json:"enabled" gorm:"default:0;not null;"`
	Host     string `json:"host" gorm:"default:'';not null;"`
	Port     int    `json:"port" gorm:"default:0;not null;"`
	Security string `json:"security" gorm:"default:'';not null;"`
	Username string `json:"username" gorm:"default:'';not null;"`
	Password string `json:"-" gorm:"default:'';not null;"`
	From     string `json:"from" gorm:"column:mail_from;default:'';not null;"`
	To       string `json:"to" gorm:"column:mail_to;default:'';not null;"`
	TimeModel
}
