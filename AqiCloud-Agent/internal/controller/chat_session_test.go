package controller

import (
	"net/http/httptest"
	"testing"

	"github.com/aqi/AqiCloud-Agent/internal/model"
	"github.com/gin-gonic/gin"
)

func TestToChatSessionDTO(t *testing.T) {
	dto := toChatSessionDTO(model.ChatSession{
		ID:       "s_1",
		Title:    "测试会话",
		Messages: `[{"isUser":true,"content":"你好"},{"isUser":false,"content":"世界"}]`,
		Pinned:   true,
	})
	msgs, ok := dto.Messages.([]any)
	if !ok || len(msgs) != 2 {
		t.Fatalf("expected 2 parsed messages, got %#v", dto.Messages)
	}
	if !dto.Pinned || dto.ID != "s_1" || dto.Title != "测试会话" {
		t.Fatalf("unexpected dto fields: %+v", dto)
	}

	bad := toChatSessionDTO(model.ChatSession{ID: "s_2", Messages: "not-json"})
	arr, ok := bad.Messages.([]any)
	if !ok || len(arr) != 0 {
		t.Fatalf("expected empty array for invalid JSON, got %#v", bad.Messages)
	}
}

func TestAccountIDFromCtx(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Set("account_id", int64(42))
	if got := accountIDFromCtx(ctx); got != 42 {
		t.Fatalf("accountIDFromCtx = %d, want 42", got)
	}

	emptyRec := httptest.NewRecorder()
	emptyCtx, _ := gin.CreateTestContext(emptyRec)
	if got := accountIDFromCtx(emptyCtx); got != 0 {
		t.Fatalf("accountIDFromCtx on empty ctx = %d, want 0", got)
	}
}
