package model

// BackupSetting is the single row that says when backups are made.
type BackupSetting struct {
	IdModel
	Schedule string `json:"schedule" gorm:"default:'off';not null;"`
	Hour     int    `json:"hour" gorm:"default:3;not null;"`
	Email    bool   `json:"email" gorm:"default:0;not null;"`
	// Key opens the backups. It is shown once, when it is made.
	Key       string `json:"-" gorm:"column:backup_key;default:'';not null;"`
	KeyMadeAt int64  `json:"key_made_at" gorm:"default:0;not null;"`
	LastTry   int64  `json:"last_try" gorm:"default:0;not null;"`
	LastDone  int64  `json:"last_done" gorm:"default:0;not null;"`
	LastError string `json:"last_error" gorm:"default:'';not null;"`
	TimeModel
}
