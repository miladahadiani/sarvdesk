package model

// TwoFactor holds the authenticator app of a user who signs in with a local password.
type TwoFactor struct {
	IdModel
	UserId      uint   `json:"-" gorm:"not null;uniqueIndex"`
	Secret      string `json:"-" gorm:"default:'';not null;"`
	LastStep    int64  `json:"-" gorm:"default:0;not null;"`
	Recovery    string `json:"-" gorm:"type:text;"`
	Failures    int    `json:"-" gorm:"default:0;not null;"`
	LockedUntil int64  `json:"-" gorm:"default:0;not null;"`
	TimeModel
}
