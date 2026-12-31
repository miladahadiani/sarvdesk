package service

import (
	"slices"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/gorm"
)

type PeerService struct {
}

// FindById 根据id查找
func (ps *PeerService) FindById(id string) *model.Peer {
	p := &model.Peer{}
	DB.Where("id = ?", id).First(p)
	return p
}
func (ps *PeerService) FindByUuid(uuid string) *model.Peer {
	p := &model.Peer{}
	DB.Where("uuid = ?", uuid).First(p)
	return p
}
func (ps *PeerService) InfoByRowId(id uint) *model.Peer {
	p := &model.Peer{}
	DB.Where("row_id = ?", id).First(p)
	return p
}

// FindByUserIdAndUuid 根据用户id和uuid查找peer
func (ps *PeerService) FindByUserIdAndUuid(uuid string, userId uint) *model.Peer {
	p := &model.Peer{}
	DB.Where("uuid = ? and user_id = ?", uuid, userId).First(p)
	return p
}

// UuidBindUserId 绑定用户id
func (ps *PeerService) UuidBindUserId(deviceId string, uuid string, userId uint) {
	peer := ps.FindByUuid(uuid)
	// 如果存在则更新
	if peer.RowId > 0 {
		peer.UserId = userId
		ps.Update(peer)
	} else {
		// 不存在则创建
		/*if deviceId != "" {
			DB.Create(&model.Peer{
				Id:     deviceId,
				Uuid:   uuid,
				UserId: userId,
			})
		}*/
	}
}

// UuidUnbindUserId 解绑用户id, 用于用户注销
func (ps *PeerService) UuidUnbindUserId(uuid string, userId uint) {
	peer := ps.FindByUserIdAndUuid(uuid, userId)
	if peer.RowId > 0 {
		DB.Model(peer).Update("user_id", 0)
	}
}

// EraseUserId 清除用户id, 用于用户删除
func (ps *PeerService) EraseUserId(userId uint) error {
	return DB.Model(&model.Peer{}).Where("user_id = ?", userId).Update("user_id", 0).Error
}

// ListByUserIds 根据用户id取列表
func (ps *PeerService) ListByUserIds(userIds []uint, page, pageSize uint) (res *model.PeerList) {
	res = &model.PeerList{}
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	tx := DB.Model(&model.Peer{})
	tx.Where("user_id in (?)", userIds)
	tx.Count(&res.Total)
	tx.Scopes(Paginate(page, pageSize))
	tx.Find(&res.Peers)
	return
}

func (ps *PeerService) List(page, pageSize uint, where func(tx *gorm.DB)) (res *model.PeerList) {
	res = &model.PeerList{}
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	tx := DB.Model(&model.Peer{})
	if where != nil {
		where(tx)
	}
	tx.Count(&res.Total)
	tx.Scopes(Paginate(page, pageSize))
	tx.Find(&res.Peers)
	return
}

// ListFilterByUserId 根据用户id过滤Peer列表
func (ps *PeerService) ListFilterByUserId(page, pageSize uint, where func(tx *gorm.DB), userId uint) (res *model.PeerList) {
	userWhere := func(tx *gorm.DB) {
		tx.Where("user_id = ?", userId)
		// 如果还有额外的筛选条件，执行它
		if where != nil {
			where(tx)
		}
	}
	return ps.List(page, pageSize, userWhere)
}

// Create 创建
func (ps *PeerService) Create(u *model.Peer) error {
	res := DB.Create(u).Error
	return res
}

// Delete 删除, 同时也应该删除token
func (ps *PeerService) Delete(u *model.Peer) error {
	uuid := u.Uuid
	err := DB.Delete(u).Error
	if err != nil {
		return err
	}
	// 删除token
	return AllService.UserService.FlushTokenByUuid(uuid)
}

// GetUuidListByIDs 根据ids获取uuid列表
func (ps *PeerService) GetUuidListByIDs(ids []uint) ([]string, error) {
	var uuids []string
	err := DB.Model(&model.Peer{}).
		Where("row_id in (?)", ids).
		Pluck("uuid", &uuids).Error
	//过滤uuids中的空字符串
	var newUuids []string
	for _, uuid := range uuids {
		if uuid != "" {
			newUuids = append(newUuids, uuid)
		}
	}
	return newUuids, err
}

// BatchDelete 批量删除, 同时也应该删除token
func (ps *PeerService) BatchDelete(ids []uint) error {
	uuids, err := ps.GetUuidListByIDs(ids)
	err = DB.Where("row_id in (?)", ids).Delete(&model.Peer{}).Error
	if err != nil {
		return err
	}
	// 删除token
	return AllService.UserService.FlushTokenByUuids(uuids)
}

// Genuine tells whether a message about this computer comes from the computer itself. Its device key
// is not public like its ID. After a day offline a new key is accepted, for a computer that was set up again.
func (ps *PeerService) Genuine(p *model.Peer, uuid string) bool {
	return p.Uuid == "" || p.Uuid == uuid || p.LastOnlineTime < time.Now().Add(-24*time.Hour).Unix() && time.Time(p.UpdatedAt).Before(time.Now().Add(-24*time.Hour))
}

// SetGroup moves computers to a group, or out of every group with 0.
func (ps *PeerService) SetGroup(rowIds []uint, groupId uint) error {
	return DB.Model(&model.Peer{}).Where("row_id in (?)", rowIds).Update("group_id", groupId).Error
}

// MayConnect tells whether this technician may open the computer with this ID.
func (ps *PeerService) MayConnect(u *model.User, id string) bool {
	if AllService.UserService.IsAdmin(u) || u.Limited != nil && !*u.Limited {
		return true
	}
	var groups []uint
	if err := DB.Model(&model.Peer{}).Where("id = ? and group_id > 0", id).Pluck("group_id", &groups).Error; err != nil {
		Logger.Error("Access check: ", err)
		return false
	}
	if len(groups) == 0 {
		groups = []uint{0}
	}
	for _, g := range groups {
		if !slices.Contains(u.AccessGroups, g) {
			return false
		}
	}
	return true
}

// Openable keeps the rows whose computer this user may open, by the same rule as MayConnect.
func (ps *PeerService) Openable(q *gorm.DB, column string, u *model.User) *gorm.DB {
	if AllService.UserService.IsAdmin(u) || u.Limited != nil && !*u.Limited {
		return q
	}
	if len(u.AccessGroups) == 0 {
		return q.Where("1 = 0")
	}
	peers := func() *gorm.DB { return DB.Model(&model.Peer{}).Select("id").Where("group_id > 0") }
	q = q.Where(column+" not in (?)", peers().Where("group_id not in ?", u.AccessGroups))
	if !slices.Contains(u.AccessGroups, 0) {
		q = q.Where(column+" in (?)", peers().Where("group_id in ?", u.AccessGroups))
	}
	return q
}

// Update 更新
func (ps *PeerService) Update(u *model.Peer) error {
	return DB.Model(u).Updates(u).Error
}
