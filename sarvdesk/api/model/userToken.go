package model

type UserToken struct {
	IdModel
	UserId     uint   `json:"user_id" gorm:"default:0;not null;index"`
	DeviceUuid string `json:"device_uuid" gorm:"default:'';omitempty;"`
	DeviceId   string `json:"device_id" gorm:"default:'';omitempty;"`
	Token      string `json:"token" gorm:"default:'';not null;index"`
	ExpiredAt  int64  `json:"expired_at" gorm:"default:0;not null;"`
	// When and from where it was used last, and whether by the app or the panel. For the map.
	LastSeen int64  `json:"last_seen" gorm:"default:0;not null;index"`
	LastIp   string `json:"last_ip" gorm:"default:'';not null;"`
	ByApp    bool   `json:"by_app" gorm:"default:false;not null;"`
	TimeModel
}

type UserTokenList struct {
	UserTokens []UserToken `json:"list"`
	Pagination
}
