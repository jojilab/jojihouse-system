package repository

import (
	"encoding/json"
	"jojihouse-system/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNoticeLongStayContent(t *testing.T) {
	var got WebhookPayload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	t.Setenv("WEBHOOK_HOUSE_ADMIN_URL", server.URL)

	now := time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC)
	users := []model.CurrentUser{
		{Name: "A", EnteredAt: now.Add(-48*time.Hour - 10*time.Minute)},
		{Name: "B", EnteredAt: now.Add(-25 * time.Hour)},
		{Name: "C", EnteredAt: now.Add(-time.Hour)},
	}
	if err := NewDiscordNoticeRepository().NoticeLongStay(users, now); err != nil {
		t.Fatal(err)
	}

	// 最も長く滞在しているユーザーの経過時間が入る
	want := "滞在時間が48時間を超えているメンバーがいます。\n打刻漏れが無いか確認してください。"
	if got.Content != want {
		t.Errorf("content = %q, want %q", got.Content, want)
	}
}
