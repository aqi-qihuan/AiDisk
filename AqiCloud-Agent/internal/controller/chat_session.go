package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aqi/AqiCloud-Agent/internal/config"
	"github.com/aqi/AqiCloud-Agent/internal/model"
	"github.com/aqi/AqiCloud-Agent/internal/util"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ChatSessionController 会话书架：跨设备持久化 AI 对话
type ChatSessionController struct{}

func NewChatSessionController() *ChatSessionController {
	return &ChatSessionController{}
}

func (c *ChatSessionController) Register(r *gin.RouterGroup) {
	group := r.Group("/api/chat/session")
	group.GET("/list", c.list)
	group.POST("/save", c.save)
	group.POST("/pin", c.pin)
	group.POST("/delete", c.delete)
}

func accountIDFromCtx(ctx *gin.Context) int64 {
	v, _ := ctx.Get("account_id")
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	}
	return 0
}

func toChatSessionDTO(s model.ChatSession) model.ChatSessionDTO {
	var msgs any = []any{}
	if strings.TrimSpace(s.Messages) != "" {
		if err := json.Unmarshal([]byte(s.Messages), &msgs); err != nil {
			msgs = []any{}
		}
	}
	return model.ChatSessionDTO{
		ID:        s.ID,
		Title:     s.Title,
		Messages:  msgs,
		Pinned:    s.Pinned,
		UpdatedAt: s.GmtModified.UnixMilli(),
	}
}

// list 获取当前账号的全部会话（置顶优先、最近更新在前）
func (c *ChatSessionController) list(ctx *gin.Context) {
	accountID := accountIDFromCtx(ctx)
	if accountID == 0 {
		ctx.JSON(http.StatusOK, model.Error("未登录", model.CodeNotLogin))
		return
	}
	var sessions []model.ChatSession
	if err := config.GetDB().
		Where("account_id = ?", accountID).
		Order("pinned DESC, gmt_modified DESC").
		Find(&sessions).Error; err != nil {
		ctx.JSON(http.StatusOK, model.Error("查询会话失败: "+err.Error(), 500))
		return
	}
	out := make([]model.ChatSessionDTO, 0, len(sessions))
	for _, s := range sessions {
		out = append(out, toChatSessionDTO(s))
	}
	ctx.JSON(http.StatusOK, model.Success(out))
}

// save 新建或更新会话
func (c *ChatSessionController) save(ctx *gin.Context) {
	accountID := accountIDFromCtx(ctx)
	if accountID == 0 {
		ctx.JSON(http.StatusOK, model.Error("未登录", model.CodeNotLogin))
		return
	}
	var req model.ChatSessionSaveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, model.Error("参数错误", model.CodeParamError))
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "新对话"
	}
	if runes := []rune(title); len(runes) > 60 {
		title = string(runes[:60])
	}
	msgs := strings.TrimSpace(string(req.Messages))
	if msgs == "" {
		msgs = "[]"
	}
	var probe any
	if err := json.Unmarshal([]byte(msgs), &probe); err != nil {
		ctx.JSON(http.StatusOK, model.Error("消息格式错误", model.CodeParamError))
		return
	}
	if _, ok := probe.([]any); !ok {
		ctx.JSON(http.StatusOK, model.Error("消息格式错误：messages 必须是数组", model.CodeParamError))
		return
	}
	db := config.GetDB()
	now := time.Now()

	if req.ID == "" {
		pinned := false
		if req.Pinned != nil {
			pinned = *req.Pinned
		}
		session := model.ChatSession{
			ID:          "s_" + strconv.FormatInt(util.NextID(), 10),
			AccountID:   accountID,
			Title:       title,
			Messages:    msgs,
			Pinned:      pinned,
			GmtCreate:   now,
			GmtModified: now,
		}
		if err := db.Create(&session).Error; err != nil {
			ctx.JSON(http.StatusOK, model.Error("保存会话失败: "+err.Error(), 500))
			return
		}
		ctx.JSON(http.StatusOK, model.Success(toChatSessionDTO(session)))
		return
	}

	var existing model.ChatSession
	if err := db.Where("id = ? AND account_id = ?", req.ID, accountID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, model.Error("会话不存在", model.CodeParamError))
			return
		}
		ctx.JSON(http.StatusOK, model.Error("查询会话失败: "+err.Error(), 500))
		return
	}
	updates := map[string]any{
		"title":        title,
		"messages":     msgs,
		"gmt_modified": now,
	}
	if req.Pinned != nil {
		updates["pinned"] = *req.Pinned
		existing.Pinned = *req.Pinned
	}
	if err := db.Model(&model.ChatSession{}).
		Where("id = ? AND account_id = ?", req.ID, accountID).
		Updates(updates).Error; err != nil {
		ctx.JSON(http.StatusOK, model.Error("保存会话失败: "+err.Error(), 500))
		return
	}
	existing.Title = title
	existing.Messages = msgs
	existing.GmtModified = now
	ctx.JSON(http.StatusOK, model.Success(toChatSessionDTO(existing)))
}

// pin 置顶 / 取消置顶
func (c *ChatSessionController) pin(ctx *gin.Context) {
	accountID := accountIDFromCtx(ctx)
	if accountID == 0 {
		ctx.JSON(http.StatusOK, model.Error("未登录", model.CodeNotLogin))
		return
	}
	var req model.ChatSessionPinRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, model.Error("参数错误", model.CodeParamError))
		return
	}
	now := time.Now()
	res := config.GetDB().Model(&model.ChatSession{}).
		Where("id = ? AND account_id = ?", req.ID, accountID).
		Updates(map[string]any{"pinned": req.Pinned, "gmt_modified": now})
	if res.Error != nil {
		ctx.JSON(http.StatusOK, model.Error("更新失败: "+res.Error.Error(), 500))
		return
	}
	if res.RowsAffected == 0 {
		ctx.JSON(http.StatusOK, model.Error("会话不存在", model.CodeParamError))
		return
	}
	ctx.JSON(http.StatusOK, model.Success(true))
}

// delete 删除会话
func (c *ChatSessionController) delete(ctx *gin.Context) {
	accountID := accountIDFromCtx(ctx)
	if accountID == 0 {
		ctx.JSON(http.StatusOK, model.Error("未登录", model.CodeNotLogin))
		return
	}
	var req model.ChatSessionDeleteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, model.Error("参数错误", model.CodeParamError))
		return
	}
	res := config.GetDB().
		Where("id = ? AND account_id = ?", req.ID, accountID).
		Delete(&model.ChatSession{})
	if res.Error != nil {
		ctx.JSON(http.StatusOK, model.Error("删除失败: "+res.Error.Error(), 500))
		return
	}
	if res.RowsAffected == 0 {
		ctx.JSON(http.StatusOK, model.Error("会话不存在", model.CodeParamError))
		return
	}
	ctx.JSON(http.StatusOK, model.Success(true))
}
