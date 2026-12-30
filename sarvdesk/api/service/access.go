package service

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Why a computer cannot be reached.
const (
	RefusedBlocked = "blocked"
	RefusedUnknown = "unknown"
	RefusedNetwork = "network"

	addressesKept = 2000
	seenRecently  = 30 * 24 * time.Hour
)

var (
	ErrAddress     = errors.New("Enter an address such as 203.0.113.7, or a range such as 203.0.113.0/24.")
	ErrAddressName = errors.New("The name is too long.")
	ErrAddressSame = errors.New("This address is already in the list.")
	ErrAddressMany = errors.New("The list is full.")
	ErrAddressNone = errors.New("Add an address first. With an empty list nobody could be reached.")
	ErrAddressLast = errors.New("This is the last address. Turn off the list first, then delete it.")
	accessLock     sync.Mutex
	// The address each computer had when the ID server last asked about it.
	lastAddress sync.Map
)

type AccessService struct{}

func (s *AccessService) Setting() *model.AccessSetting {
	a := &model.AccessSetting{}
	DB.First(a)
	return a
}

func (s *AccessService) Addresses() (list []*model.AccessAddress) {
	DB.Order("name, id").Find(&list)
	return list
}

func parseRange(text string) (netip.Prefix, error) {
	text = strings.TrimSpace(text)
	if ip, err := netip.ParseAddr(text); err == nil && ip.Zone() == "" {
		ip = ip.Unmap()
		return netip.PrefixFrom(ip, ip.BitLen()), nil
	}
	p, err := netip.ParsePrefix(text)
	// A range this wide is a typing mistake.
	if err != nil || p.Addr().Is4In6() || p.Bits() < 8 {
		return p, ErrAddress
	}
	return p.Masked(), nil
}

func rangeText(p netip.Prefix) string {
	if p.IsSingleIP() {
		return p.Addr().String()
	}
	return p.String()
}

// accessRules is everything that decides about one computer, read once.
type accessRules struct {
	setting *model.AccessSetting
	ranges  []netip.Prefix
	states  map[string]string
	known   map[string]bool
}

// rules reads what is needed to judge these computers. An error means that nobody may be let in.
func (s *AccessService) rules(ids []string) (*accessRules, error) {
	r := &accessRules{setting: &model.AccessSetting{}, states: map[string]string{}, known: map[string]bool{}}
	if err := DB.Limit(1).Find(r.setting).Error; err != nil {
		return nil, err
	}
	var decided []*model.AccessComputer
	if err := DB.Where("id in ?", ids).Find(&decided).Error; err != nil {
		return nil, err
	}
	for _, c := range decided {
		r.states[c.Id] = c.State
	}
	if r.setting.KnownOnly {
		var known []string
		if err := DB.Model(&model.Peer{}).Where("id in ? and group_id > 0", ids).Pluck("id", &known).Error; err != nil {
			return nil, err
		}
		// A technician could otherwise approve a computer with an entry in their own book.
		var inBooks []string
		admins := DB.Model(&model.User{}).Select("id").Where("is_admin = ?", true)
		if err := DB.Model(&model.AddressBook{}).Where("id in ? and user_id in (?)", ids, admins).Pluck("id", &inBooks).Error; err != nil {
			return nil, err
		}
		for _, id := range append(known, inBooks...) {
			r.known[id] = true
		}
	}
	if r.listCounts() {
		var list []*model.AccessAddress
		if err := DB.Find(&list).Error; err != nil {
			return nil, err
		}
		for _, a := range list {
			if p, err := parseRange(a.Range); err == nil {
				r.ranges = append(r.ranges, p)
			}
		}
	}
	return r, nil
}

func (r *accessRules) listCounts() bool {
	return r.setting.ListOn && time.Now().Unix() >= r.setting.OpenUntil
}

func (r *accessRules) refusal(id string) string {
	switch {
	case r.states[id] == model.AccessBlocked:
		return RefusedBlocked
	case r.setting.KnownOnly && r.states[id] != model.AccessAllowed && !r.known[id]:
		return RefusedUnknown
	}
	return ""
}

func (r *accessRules) networkAllowed(address string) bool {
	if !r.listCounts() {
		return true
	}
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	for _, p := range r.ranges {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// Refusal says why nobody can open this computer now, or "". The ID server gives the address that the
// computer is connected from, and "offline" when it is not connected.
func (s *AccessService) Refusal(id, address string) (string, error) {
	r, err := s.rules([]string{id})
	if err != nil {
		return "", err
	}
	if why := r.refusal(id); why != "" {
		return why, nil
	}
	if address == "offline" {
		return "", nil
	}
	if !r.networkAllowed(address) {
		return RefusedNetwork, nil
	}
	lastAddress.Store(id, address)
	return "", nil
}

// MustStop tells whether a session that is already open has to end.
func (s *AccessService) MustStop(id string) bool {
	r, err := s.rules([]string{id})
	if err != nil {
		return false
	}
	if r.refusal(id) != "" {
		return true
	}
	address, known := lastAddress.Load(id)
	return known && !r.networkAllowed(address.(string))
}

// Mark fills in why each of these computers cannot be opened now.
func (s *AccessService) Mark(peers []*model.Peer) {
	if len(peers) == 0 {
		return
	}
	ids := make([]string, 0, len(peers))
	for _, p := range peers {
		ids = append(ids, p.Id)
	}
	r, err := s.rules(ids)
	if err != nil {
		Logger.Error("Access rules: ", err)
		return
	}
	for _, p := range peers {
		p.Access = r.refusal(p.Id)
		if p.Access == "" && p.LastOnlineIp != "" && !r.networkAllowed(p.LastOnlineIp) {
			p.Access = RefusedNetwork
		}
	}
}

// AccessPeer is a computer that an admin may want to decide about.
type AccessPeer struct {
	Id       string `json:"id"`
	Hostname string `json:"hostname"`
	Ip       string `json:"ip"`
	At       int64  `json:"at"`
	Known    bool   `json:"known"`
	Listed   bool   `json:"listed"`
	Blocked  bool   `json:"blocked"`
}

// Computers judges the computers of the last month as if both rules were on, so the panel can show
// beforehand what turning them on would do.
func (s *AccessService) Computers() ([]*AccessPeer, error) {
	var peers []*model.Peer
	if err := DB.Where("last_online_time > ?", time.Now().Add(-seenRecently).Unix()).Order("last_online_time desc").Limit(500).Find(&peers).Error; err != nil {
		return nil, err
	}
	res := []*AccessPeer{}
	if len(peers) == 0 {
		return res, nil
	}
	known, listed := map[string]bool{}, []netip.Prefix{}
	var inBooks []string
	admins := DB.Model(&model.User{}).Select("id").Where("is_admin = ?", true)
	DB.Model(&model.AddressBook{}).Where("user_id in (?)", admins).Pluck("id", &inBooks)
	for _, id := range inBooks {
		known[id] = true
	}
	states := map[string]string{}
	for _, c := range s.Decided() {
		states[c.Id] = c.State
	}
	for _, a := range s.Addresses() {
		if p, err := parseRange(a.Range); err == nil {
			listed = append(listed, p)
		}
	}
	on := &accessRules{setting: &model.AccessSetting{ListOn: true}, ranges: listed}
	for _, p := range peers {
		res = append(res, &AccessPeer{p.Id, p.Hostname, p.LastOnlineIp, p.LastOnlineTime,
			p.GroupId > 0 || known[p.Id] || states[p.Id] == model.AccessAllowed, on.networkAllowed(p.LastOnlineIp), states[p.Id] == model.AccessBlocked})
	}
	return res, nil
}

func (s *AccessService) Decided() (list []*model.AccessComputer) {
	DB.Order("decided_at desc").Find(&list)
	return list
}

func (s *AccessService) saveSetting(change func(a *model.AccessSetting)) error {
	a := s.Setting()
	change(a)
	return DB.Save(a).Error
}

func (s *AccessService) SetRules(listOn, knownOnly bool, by, ip string) error {
	accessLock.Lock()
	defer accessLock.Unlock()
	var n int64
	DB.Model(&model.AccessAddress{}).Count(&n)
	if listOn && n == 0 {
		return ErrAddressNone
	}
	old := s.Setting()
	if old.ListOn == listOn && old.KnownOnly == knownOnly {
		return nil
	}
	if err := s.saveSetting(func(a *model.AccessSetting) { a.ListOn, a.KnownOnly, a.OpenUntil = listOn, knownOnly, 0 }); err != nil {
		return err
	}
	on := map[bool]string{true: "on", false: "off"}
	AllService.AlertService.SendAlert(fmt.Sprint("access:rules", listOn, knownOnly), "customer access rules changed",
		fmt.Sprintf("%s changed the rules from %s. Only allowed networks: %s. Only approved computers: %s.", by, ip, on[listOn], on[knownOnly]))
	return nil
}

// Open lets every network in for some hours. 0 ends that.
func (s *AccessService) Open(hours int, by, ip string) error {
	accessLock.Lock()
	defer accessLock.Unlock()
	until := int64(0)
	if hours > 0 {
		until = time.Now().Add(time.Duration(hours) * time.Hour).Unix()
	}
	if err := s.saveSetting(func(a *model.AccessSetting) { a.OpenUntil = until }); err != nil {
		return err
	}
	if hours > 0 {
		AllService.AlertService.SendAlert(fmt.Sprint("access:open", hours), "every network allowed for a while",
			fmt.Sprintf("%s allowed customers from every network for %d hours, from %s. After that the list counts again.", by, hours, ip))
	}
	return nil
}

func (s *AccessService) SaveAddress(id uint, name, text, by string) error {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > 100 {
		return ErrAddressName
	}
	p, err := parseRange(text)
	if err != nil {
		return err
	}
	accessLock.Lock()
	defer accessLock.Unlock()
	a := &model.AccessAddress{Name: name, Range: rangeText(p), By: by}
	var same, all int64
	DB.Model(&model.AccessAddress{}).Where("ip_range = ? and id <> ?", a.Range, id).Count(&same)
	DB.Model(&model.AccessAddress{}).Count(&all)
	if same > 0 {
		return ErrAddressSame
	}
	if id > 0 {
		res := DB.Model(&model.AccessAddress{}).Where("id = ?", id).Updates(map[string]interface{}{"name": a.Name, "ip_range": a.Range, "added_by": by})
		if res.Error == nil && res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return res.Error
	}
	if all >= addressesKept {
		return ErrAddressMany
	}
	return DB.Create(a).Error
}

func (s *AccessService) DeleteAddress(id uint) error {
	accessLock.Lock()
	defer accessLock.Unlock()
	var others int64
	DB.Model(&model.AccessAddress{}).Where("id <> ?", id).Count(&others)
	if others == 0 && s.Setting().ListOn {
		return ErrAddressLast
	}
	return DB.Delete(&model.AccessAddress{}, id).Error
}

// Decide blocks or approves computers. An empty state takes the decision back.
func (s *AccessService) Decide(ids []string, state, by string) error {
	if state == "" {
		return DB.Where("id in ?", ids).Delete(&model.AccessComputer{}).Error
	}
	list := make([]*model.AccessComputer, 0, len(ids))
	for _, id := range ids {
		list = append(list, &model.AccessComputer{Id: id, State: state, By: by, At: time.Now().Unix()})
	}
	return DB.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(list, 100).Error
}

// AlertNewComputer tells admins that a computer waits for approval. One alert covers all that come within
// a quarter of an hour, so strangers cannot use up the alerts.
func (s *AccessService) AlertNewComputer(p *model.Peer, ip string) {
	if s.Setting().KnownOnly {
		AllService.AlertService.SendAlert("access:new", "new computer waits for approval",
			fmt.Sprintf("The computer %s (%s) at %s is new. Nobody can connect to it until an admin approves it on the Customer access page.", p.Id, p.Hostname, ip))
	}
}
