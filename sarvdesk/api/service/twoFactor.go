package service

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/utils"
)

const (
	twoFactorIssuer       = "Sarvdesk"
	twoFactorMaxFailures  = 5
	twoFactorLockTime     = 15 * time.Minute
	twoFactorChallengeTtl = 5 * time.Minute
	twoFactorRecovery     = 8
)

var (
	ErrTwoFactorCode    = errors.New("That code is wrong or was already used. Wait for the next one and try again.")
	ErrTwoFactorLocked  = errors.New("Too many wrong codes. Try again in 15 minutes.")
	ErrTwoFactorExpired = errors.New("This sign-in took too long. Enter your password again.")
	ErrTwoFactorSetup   = errors.New("Set up two-factor sign-in first: open the admin panel and sign in there once.")
)

// TwoFactorChallenge is a sign-in whose password was right and whose code is still missing.
type TwoFactorChallenge struct {
	UserId uint
	// Client ties the challenge to the place that started it, so it cannot be finished elsewhere.
	Client string
	// Secret is set only while a new authenticator app is being added.
	Secret  string
	expires time.Time
	fails   int
}

type TwoFactorService struct{}

var twoFactorState = struct {
	sync.Mutex
	challenges map[string]*TwoFactorChallenge
	now        func() time.Time
}{challenges: map[string]*TwoFactorChallenge{}, now: time.Now}

func twoFactorInfo(userId uint) *model.TwoFactor {
	t := &model.TwoFactor{}
	DB.Where("user_id = ?", userId).First(t)
	return t
}

func (s *TwoFactorService) TwoFactorEnabled(userId uint) bool {
	return twoFactorInfo(userId).Id != 0
}

// TwoFactorEnabledFor returns which of the users have an authenticator app.
func (s *TwoFactorService) TwoFactorEnabledFor() (ids []uint) {
	DB.Model(&model.TwoFactor{}).Pluck("user_id", &ids)
	return ids
}

func (s *TwoFactorService) TwoFactorRecoveryLeft(userId uint) int {
	return len(strings.Fields(twoFactorInfo(userId).Recovery))
}

// BeginTwoFactor is called after the password was accepted. An empty key means no code is needed.
func (s *TwoFactorService) BeginTwoFactor(u *model.User, client string) (key string, ch *TwoFactorChallenge, url string, err error) {
	enabled := s.TwoFactorEnabled(u.Id)
	if !enabled && !Config.App.RequireTwoFactor {
		return "", nil, "", nil
	}
	ch = &TwoFactorChallenge{UserId: u.Id, Client: client}
	if !enabled {
		if ch.Secret, err = utils.NewTotpSecret(); err != nil {
			return "", nil, "", err
		}
		url = utils.TotpUrl(twoFactorIssuer, u.Username, ch.Secret)
	}
	if key, err = utils.RandomHex(32); err != nil {
		return "", nil, "", err
	}
	twoFactorState.Lock()
	defer twoFactorState.Unlock()
	now := twoFactorState.now()
	for k, c := range twoFactorState.challenges {
		if now.After(c.expires) {
			delete(twoFactorState.challenges, k)
		}
	}
	ch.expires = now.Add(twoFactorChallengeTtl)
	twoFactorState.challenges[key] = ch
	return key, ch, url, nil
}

// FinishTwoFactor checks the code. It returns recovery codes when a new authenticator app was added.
func (s *TwoFactorService) FinishTwoFactor(key, client, code string) (u *model.User, recovery []string, err error) {
	twoFactorState.Lock()
	defer twoFactorState.Unlock()
	ch, ok := twoFactorState.challenges[key]
	if !ok || ch.Client != client || twoFactorState.now().After(ch.expires) {
		return nil, nil, ErrTwoFactorExpired
	}
	u = AllService.UserService.InfoById(ch.UserId)
	if u.Id == 0 || !AllService.UserService.CheckUserEnable(u) {
		delete(twoFactorState.challenges, key)
		return nil, nil, ErrTwoFactorExpired
	}
	if ch.Secret == "" {
		err = checkTwoFactorCode(u.Id, code)
	} else {
		recovery, err = addTwoFactor(u, ch.Secret, code)
	}
	if err != nil {
		if ch.fails++; ch.fails >= twoFactorMaxFailures || errors.Is(err, ErrTwoFactorExpired) {
			delete(twoFactorState.challenges, key)
		}
		return nil, nil, err
	}
	delete(twoFactorState.challenges, key)
	return u, recovery, nil
}

func addTwoFactor(u *model.User, secret, code string) ([]string, error) {
	// Another sign-in may have added an app since this one started. That one stays.
	if twoFactorInfo(u.Id).Id != 0 {
		return nil, ErrTwoFactorExpired
	}
	step, ok := utils.MatchTotp(secret, strings.TrimSpace(code), twoFactorState.now(), 0)
	if !ok {
		return nil, ErrTwoFactorCode
	}
	codes, hashes, err := utils.NewRecoveryCodes(twoFactorRecovery)
	if err != nil {
		return nil, err
	}
	err = DB.Create(&model.TwoFactor{UserId: u.Id, Secret: secret, LastStep: step, Recovery: strings.Join(hashes, " ")}).Error
	if err != nil {
		return nil, err
	}
	AllService.AlertService.SendAlert("2fa-on:"+u.Username, "two-factor sign-in set up for "+u.Username, u.Username+" added an authenticator app.")
	// Sign out everything that got in with the password alone.
	return codes, AllService.UserService.FlushToken(u)
}

// checkTwoFactorCode accepts an app code or a recovery code, each once. The caller holds the lock.
func checkTwoFactorCode(userId uint, code string) error {
	t := twoFactorInfo(userId)
	if t.Id == 0 {
		return ErrTwoFactorExpired
	}
	now := twoFactorState.now()
	if t.LockedUntil > now.Unix() {
		return ErrTwoFactorLocked
	}
	code = strings.TrimSpace(code)
	save := func(values map[string]interface{}) error {
		return DB.Model(&model.TwoFactor{}).Where("id = ?", t.Id).Updates(values).Error
	}
	if step, ok := utils.MatchTotp(t.Secret, code, now, t.LastStep); ok {
		return save(map[string]interface{}{"last_step": step, "failures": 0, "locked_until": 0})
	}
	hashes, hash := strings.Fields(t.Recovery), utils.HashRecoveryCode(code)
	for i, h := range hashes {
		if h == hash {
			left := append(append([]string{}, hashes[:i]...), hashes[i+1:]...)
			name := AllService.UserService.InfoById(userId).Username
			AllService.AlertService.SendAlert("recovery:"+hash, "recovery code used by "+name, fmt.Sprintf("%s used a recovery code instead of the authenticator app. %d codes are left.", name, len(left)))
			return save(map[string]interface{}{"recovery": strings.Join(left, " "), "failures": 0, "locked_until": 0})
		}
	}
	values, result := map[string]interface{}{"failures": t.Failures + 1}, ErrTwoFactorCode
	if t.Failures+1 >= twoFactorMaxFailures {
		values = map[string]interface{}{"failures": 0, "locked_until": now.Add(twoFactorLockTime).Unix()}
		result = ErrTwoFactorLocked
		name := AllService.UserService.InfoById(userId).Username
		AllService.AlertService.SendAlert("lock:"+name, "wrong codes for "+name, "Someone entered the right password for "+name+" and then five wrong codes. Codes are locked for 15 minutes. If it was not "+name+", change that password now.")
	}
	if err := save(values); err != nil {
		return err
	}
	return result
}

// ConfirmTwoFactor asks a signed-in user for a code before a sensitive change.
func (s *TwoFactorService) ConfirmTwoFactor(userId uint, code string) error {
	twoFactorState.Lock()
	defer twoFactorState.Unlock()
	return checkTwoFactorCode(userId, code)
}

func (s *TwoFactorService) NewTwoFactorRecovery(userId uint) ([]string, error) {
	codes, hashes, err := utils.NewRecoveryCodes(twoFactorRecovery)
	if err != nil {
		return nil, err
	}
	return codes, DB.Model(&model.TwoFactor{}).Where("user_id = ?", userId).Update("recovery", strings.Join(hashes, " ")).Error
}

// ResetTwoFactor removes the authenticator app and signs the user out everywhere.
func (s *TwoFactorService) ResetTwoFactor(u *model.User) error {
	twoFactorState.Lock()
	defer twoFactorState.Unlock()
	for k, c := range twoFactorState.challenges {
		if c.UserId == u.Id {
			delete(twoFactorState.challenges, k)
		}
	}
	if err := DB.Where("user_id = ?", u.Id).Delete(&model.TwoFactor{}).Error; err != nil {
		return err
	}
	AllService.AlertService.SendAlert("2fa-off:"+u.Username, "two-factor sign-in reset for "+u.Username, "The authenticator app of "+u.Username+" was removed. The next sign-in with the password sets up a new one.")
	return AllService.UserService.FlushToken(u)
}
