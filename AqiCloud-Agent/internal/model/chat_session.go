package model

import (
	"encoding/json"
	"time"
)

// ChatSession AI 对话会话（会话书架），按账号隔离
type ChatSession struct {
	ID          string    `gorm:"column:id;primaryKey;size:64" json:"id"`
	AccountID   int64     `gorm:"column:account_id;index;not null" json:"accountId"`
	Title       string    `gorm:"column:title;size:128" json:"title"`
	Messages    string    `gorm:"column:messages;type:longtext" json:"messages"`
	Pinned      bool      `gorm:"column:pinned;not null;default:false" json:"pinned"`
	GmtCreate   time.Time `gorm:"column:gmt_create;autoCreateTime" json:"gmtCreate"`
	GmtModified time.Time `gorm:"column:gmt_modified;autoUpdateTime" json:"gmtModified"`
}

func (ChatSession) TableName() string { return "chat_session" }

// ChatSessionDTO 返回给前端的会话结构
type ChatSessionDTO struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Messages  any    `json:"messages"`
	Pinned    bool   `json:"pinned"`
	UpdatedAt int64  `json:"updatedAt"`
}

// ChatSessionSaveRequest 保存会话（新建或更新）
type ChatSessionSaveRequest struct {
	ID       string          `json:"id"`
	Title    string          `json:"title"`
	Messages json.RawMessage `json:"messages"`
	Pinned   *bool           `json:"pinned"`
}

// ChatSessionPinRequest 置顶/取消置顶
type ChatSessionPinRequest struct {
	ID     string `json:"id" binding:"required"`
	Pinned bool   `json:"pinned"`
}

// ChatSessionDeleteRequest 删除会话
type ChatSessionDeleteRequest struct {
	ID string `json:"id" binding:"required"`
}
