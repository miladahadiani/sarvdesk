package model

// AppFile is the newest uploaded version of one app. The file itself is in data/apps.
type AppFile struct {
	IdModel
	Edition   string `json:"edition" gorm:"uniqueIndex;size:20;default:'';not null;"`
	Version   string `json:"version" gorm:"default:'';not null;"`
	Size      int64  `json:"size" gorm:"default:0;not null;"`
	Sha256    string `json:"sha256" gorm:"default:'';not null;"`
	By        string `json:"by" gorm:"column:uploaded_by;default:'';not null;"`
	At        int64  `json:"at" gorm:"column:uploaded_at;default:0;not null;"`
	Downloads int64  `json:"downloads" gorm:"default:0;not null;"`
	TimeModel
}
