package service

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/netip"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/lejianwen/rustdesk-api/v2/model"
)

const (
	// Computers report every 15 seconds, and the time is kept every 30.
	onlineSeconds = 60
	// The Technician app says every minute that it is open, and the panel asks for news more often.
	workingSeconds = 150
	placesMagic    = "SDPLACE1"
)

var (
	ErrPlace = errors.New("Choose a point on the map, and a name of at most 60 characters.")
	// Made by make_places.py, which describes the format. The installer downloads it.
	placesFile = "places/places.bin"
	world      = &atlas{}
)

// PlaceService tells where the online computers are, as far as their internet address shows it. Nothing
// leaves this server for that.
type PlaceService struct{}

type atlas struct {
	lock   sync.Mutex
	file   *os.File
	made   time.Time
	ranges int
	places [][5]any
}

type OnlineComputer struct {
	Id      string  `json:"id"`
	Name    string  `json:"name"`
	GroupId uint    `json:"group_id"`
	Group   string  `json:"group"`
	Place   string  `json:"place"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	// How the place is known: group, address, or empty when it is not.
	By string `json:"by"`
}

// open reads the names of the places again when there is a new file.
func (s *atlas) open() bool {
	st, err := os.Stat(placesFile)
	if err != nil {
		return false
	}
	if s.file != nil && st.ModTime().Equal(s.made) {
		return true
	}
	f, err := os.Open(placesFile)
	if err != nil {
		return false
	}
	head := make([]byte, 16)
	if _, err = io.ReadFull(f, head); err != nil || string(head[:8]) != placesMagic {
		_ = f.Close()
		return false
	}
	n, size := int64(binary.LittleEndian.Uint32(head[8:])), int64(binary.LittleEndian.Uint32(head[12:]))
	if n == 0 || 16+8*n+size != st.Size() {
		_ = f.Close()
		return false
	}
	table := make([]byte, size)
	var places [][5]any
	if _, err = f.ReadAt(table, 16+8*n); err != nil || json.Unmarshal(table, &places) != nil {
		_ = f.Close()
		return false
	}
	if s.file != nil {
		_ = s.file.Close()
	}
	s.file, s.made, s.ranges, s.places = f, st.ModTime(), int(n), places
	return true
}

func (s *atlas) number(at int64) uint32 {
	b := make([]byte, 4)
	if _, err := s.file.ReadAt(b, at); err != nil {
		return math.MaxUint32
	}
	return binary.LittleEndian.Uint32(b)
}

// find puts the place of an internet address into c. Only IPv4 has places.
func (s *atlas) find(address string, c *OnlineComputer) {
	ip, err := netip.ParseAddr(address)
	if err != nil || !ip.Unmap().Is4() || ip.IsPrivate() || !s.open() {
		return
	}
	b := ip.Unmap().As4()
	want := binary.BigEndian.Uint32(b[:])
	i := sort.Search(s.ranges, func(i int) bool { return s.number(16+4*int64(i)) > want }) - 1
	if i < 0 {
		return
	}
	n := s.number(16 + 4*int64(s.ranges+i))
	if n == 0 || int(n) >= len(s.places) {
		return
	}
	p := s.places[n]
	city, _ := p[0].(string)
	region, _ := p[1].(string)
	c.Country, _ = p[2].(string)
	c.Lat, _ = p[3].(float64)
	c.Lon, _ = p[4].(float64)
	if c.Place = city; city == "" {
		c.Place = region
	}
	c.By = "address"
}

// Online lists the online computers that this user may open.
func (s *PlaceService) Online(u *model.User) ([]*OnlineComputer, error) {
	var peers []*model.Peer
	err := AllService.PeerService.Openable(DB.Model(&model.Peer{}), "id", u).Where("last_online_time > ?", time.Now().Unix()-onlineSeconds).
		Order("hostname, id").Find(&peers).Error
	if err != nil {
		return nil, err
	}
	var groups []*model.DeviceGroup
	if err = DB.Find(&groups).Error; err != nil {
		return nil, err
	}
	groupBy := map[uint]*model.DeviceGroup{}
	for _, g := range groups {
		groupBy[g.Id] = g
	}
	world.lock.Lock()
	defer world.lock.Unlock()
	list := []*OnlineComputer{}
	for _, p := range peers {
		c := &OnlineComputer{Id: p.Id, Name: p.Alias, GroupId: p.GroupId}
		if c.Name == "" {
			c.Name = p.Hostname
		}
		g := groupBy[p.GroupId]
		if g != nil {
			c.Group = g.Name
		}
		if g != nil && g.Place != "" {
			c.Place, c.Lat, c.Lon, c.By = g.Place, g.Lat, g.Lon, "group"
		} else {
			world.find(p.LastOnlineIp, c)
		}
		list = append(list, c)
	}
	return list, nil
}

type OnlineTechnician struct {
	Id      uint    `json:"id"`
	Name    string  `json:"name"`
	Admin   bool    `json:"admin"`
	App     bool    `json:"app"`
	Place   string  `json:"place"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	By      string  `json:"by"`
}

// Technicians lists who has the Technician app or the panel open. Somebody with both is listed by the app.
func (s *PlaceService) Technicians() ([]*OnlineTechnician, error) {
	now := time.Now().Unix()
	var tokens []*model.UserToken
	err := DB.Where("last_seen > ? and expired_at > ?", now-workingSeconds, now).Order("by_app desc, last_seen desc").Find(&tokens).Error
	if err != nil {
		return nil, err
	}
	first, ids := map[uint]*model.UserToken{}, []uint{}
	for _, t := range tokens {
		if first[t.UserId] == nil {
			first[t.UserId] = t
			ids = append(ids, t.UserId)
		}
	}
	var users []*model.User
	if err = DB.Where("id in ? and status = ?", ids, model.COMMON_STATUS_ENABLE).Order("username").Find(&users).Error; err != nil {
		return nil, err
	}
	world.lock.Lock()
	defer world.lock.Unlock()
	list := []*OnlineTechnician{}
	for _, u := range users {
		t, c := first[u.Id], &OnlineComputer{}
		world.find(t.LastIp, c)
		name := u.Nickname
		if name == "" {
			name = u.Username
		}
		list = append(list, &OnlineTechnician{u.Id, name, AllService.UserService.IsAdmin(u), t.ByApp, c.Place, c.Country, c.Lat, c.Lon, c.By})
	}
	return list, nil
}

// SetGroupPlace says where the computers of a group are. Without a name the internet address decides again.
func (s *PlaceService) SetGroupPlace(id uint, name string, lat, lon float64) error {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > 60 || !(math.Abs(lat) <= 90) || !(math.Abs(lon) <= 180) {
		return ErrPlace
	}
	if name == "" {
		lat, lon = 0, 0
	}
	res := DB.Model(&model.DeviceGroup{}).Where("id = ?", id).Updates(map[string]any{"place": name, "lat": lat, "lon": lon})
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrPlace
	}
	return res.Error
}
