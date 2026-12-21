package model

import (
	"strings"
	"time"
)

const (
	RoleBanned = -1
	RoleUser   = 0
	RoleAdmin  = 1
)

// NormalizeRole 将数据库中的角色字符串转换为前端使用的数字角色
func NormalizeRole(role string) int {
	switch strings.ToUpper(strings.TrimSpace(role)) {
	case "ADMIN", "ROLE_ADMIN", "1":
		return RoleAdmin
	case "BANNED", "BAN", "ROLE_BANNED", "-1":
		return RoleBanned
	default:
		return RoleUser
	}
}

// RoleToDB 将前端数字角色转换为数据库存储的角色字符串
func RoleToDB(role int) (string, bool) {
	switch role {
	case RoleAdmin:
		return "ADMIN", true
	case RoleUser:
		return "COMMON", true
	case RoleBanned:
		return "BANNED", true
	default:
		return "", false
	}
}

type Account struct {
	ID          int64     `gorm:"column:id;primaryKey" json:"id"`
	Username    string    `gorm:"column:username" json:"username"`
	Password    string    `gorm:"column:password" json:"-"`
	AvatarURL   string    `gorm:"column:avatar_url" json:"avatarUrl"`
	Phone       string    `gorm:"column:phone;size:255" json:"phone"`
	Email       string    `gorm:"column:email" json:"email"`
	Role        string    `gorm:"column:role" json:"role"`
	Del         bool      `gorm:"column:del" json:"del"`
	GmtCreate   time.Time `gorm:"column:gmt_create;autoCreateTime" json:"gmtCreate"`
	GmtModified time.Time `gorm:"column:gmt_modified;autoUpdateTime" json:"gmtModified"`
}

func (Account) TableName() string { return "account" }

type Storage struct {
	ID          int64     `gorm:"column:id;primaryKey" json:"id"`
	AccountID   int64     `gorm:"column:account_id" json:"accountId"`
	UsedSize    int64     `gorm:"column:used_size" json:"usedSize"`
	TotalSize   int64     `gorm:"column:total_size" json:"totalSize"`
	GmtCreate   time.Time `gorm:"column:gmt_create;autoCreateTime" json:"gmtCreate"`
	GmtModified time.Time `gorm:"column:gmt_modified;autoUpdateTime" json:"gmtModified"`
}

func (Storage) TableName() string { return "storage" }

type StorageDTO struct {
	ID          int64  `json:"id"`
	AccountID   int64  `json:"accountId"`
	UsedSize    int64  `json:"usedSize"`
	TotalSize   int64  `json:"totalSize"`
	GmtCreate   string `json:"gmtCreate"`
	GmtModified string `json:"gmtModified"`
}

type AccountDTO struct {
	ID           int64       `json:"id"`
	Username     string      `json:"username"`
	AvatarURL    string      `json:"avatarUrl"`
	Phone        string      `json:"phone"`
	Email        string      `json:"email"`
	Role         int         `json:"role"`
	Del          bool        `json:"del"`
	Capacity     int64       `json:"capacity"`
	GmtCreate    string      `json:"gmtCreate"`
	GmtModified  string      `json:"gmtModified"`
	CreateTime   string      `json:"createTime"`
	UpdateTime   string      `json:"updateTime"`
	RootFileID   int64       `json:"rootFileId"`
	RootFileName string      `json:"rootFileName"`
	Storage      *StorageDTO `json:"storageDTO"`
}

// UserAdminDTO 管理员用户列表项，ID 以字符串返回避免前端精度丢失
type UserAdminDTO struct {
	ID         int64       `json:"id,string"`
	Username   string      `json:"username"`
	AvatarURL  string      `json:"avatarUrl"`
	Phone      string      `json:"phone"`
	Email      string      `json:"email"`
	Role       int         `json:"role"`
	Capacity   int64       `json:"capacity"`
	Storage    *StorageDTO `json:"storageDTO"`
	CreateTime string      `json:"createTime"`
	UpdateTime string      `json:"updateTime"`
}

type UserListResult struct {
	Records  []*UserAdminDTO `json:"records"`
	Total    int64           `json:"total"`
	Current  int             `json:"current"`
	PageSize int             `json:"pageSize"`
}
