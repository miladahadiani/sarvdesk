package service

import (
	"regexp"
	"sync"
	"time"
)

// The Support app repeats its one-time password every 10 seconds while a ticket is open on the screen.
// It is kept only in memory, so it is never in the database or a backup, and it is gone soon after the app is closed.
const helpPasswordKept = 35 * time.Second

type helpPassword struct {
	text string
	at   time.Time
}

var (
	helpPasswordText = regexp.MustCompile(`^[!-~]{4,32}$`)
	helpPasswordLock sync.Mutex
	helpPasswords    = map[uint]helpPassword{}
)

// SharePassword keeps the one-time password that the app sent with an open ticket of its own.
func (s *HelpRequestService) SharePassword(token, password string) {
	if !helpPasswordText.MatchString(password) {
		return
	}
	r := helpRequestByToken(token)
	if r.Id == 0 || r.DoneAt > 0 {
		return
	}
	helpPasswordLock.Lock()
	defer helpPasswordLock.Unlock()
	for id, p := range helpPasswords {
		if time.Since(p.at) > helpPasswordKept {
			delete(helpPasswords, id)
		}
	}
	helpPasswords[r.Id] = helpPassword{password, time.Now()}
}

func sharedPassword(id uint) string {
	helpPasswordLock.Lock()
	defer helpPasswordLock.Unlock()
	if p, ok := helpPasswords[id]; ok && time.Since(p.at) <= helpPasswordKept {
		return p.text
	}
	return ""
}
