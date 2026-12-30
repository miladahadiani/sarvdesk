package model

// AccessSetting is the single row that says which customer computers can be reached.
type AccessSetting struct {
	IdModel
	// ListOn: only computers in the networks of AccessAddress.
	ListOn bool `json:"list_on" gorm:"default:0;not null;"`
	// OpenUntil: until then the list does not count.
	OpenUntil int64 `json:"open_until" gorm:"default:0;not null;"`
	// KnownOnly: only computers that an admin has approved, grouped or put in an address book.
	KnownOnly bool `json:"known_only" gorm:"default:0;not null;"`
	TimeModel
}

// AccessAddress is one allowed network of a customer.
type AccessAddress struct {
	IdModel
	Name  string `json:"name" gorm:"default:'';not null;"`
	Range string `json:"range" gorm:"column:ip_range;default:'';not null;"`
	By    string `json:"by" gorm:"column:added_by;default:'';not null;"`
	TimeModel
}

const (
	AccessBlocked = "blocked"
	AccessAllowed = "allowed"
)

// AccessComputer is an admin's decision about one computer. It outlives the computer's entry in the list.
type AccessComputer struct {
	Id    string `json:"id" gorm:"primaryKey;size:64"`
	State string `json:"state" gorm:"default:'';not null;"`
	By    string `json:"by" gorm:"column:decided_by;default:'';not null;"`
	At    int64  `json:"at" gorm:"column:decided_at;default:0;not null;"`
}
