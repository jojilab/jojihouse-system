package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"jojihouse-system/internal/model"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Discord Webhookに送信するJSONデータ構造を定義します
type WebhookPayload struct {
	Username  string  `json:"username"`
	AvatarURL string  `json:"avatar_url"`
	Content   string  `json:"content,omitempty"`
	Embeds    []Embed `json:"embeds"`
}

type Embed struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Footer      Footer `json:"footer"`
	Color       int    `json:"color"`
}

type Footer struct {
	Text string `json:"text"`
}

// 日本語の曜日スライス
var weekdays = []string{"日", "月", "火", "水", "木", "金", "土"}

type DiscordNoticeRepository struct{}

func NewDiscordNoticeRepository() *DiscordNoticeRepository {
	return &DiscordNoticeRepository{}
}

func (r *DiscordNoticeRepository) NoticeEntry(userName string, remainingEntries string) {
	err := r.noticeAccess(userName, "入室", remainingEntries)
	if err != nil {
		log.Printf("[Webhook] Error sending entry notice: %v\n", err)
	} else {
		log.Println("[Webhook] ", "Entry notice sent successfully")
	}
}

func (r *DiscordNoticeRepository) NoticeExit(userName string, remainingEntries string) {
	err := r.noticeAccess(userName, "退室", remainingEntries)
	if err != nil {
		log.Printf("[Webhook] Error sending entry notice: %v\n", err)
	} else {
		log.Println("[Webhook] ", "Exit notice sent successfully")
	}
}

// 長時間滞在しているユーザーがいることを、在室メンバーの一覧を付けてハウス管理者向けのチャンネルに通知
func (r *DiscordNoticeRepository) NoticeLongStay(users []model.CurrentUser, now time.Time) error {
	lines := make([]string, 0, len(users))
	longestHours := 0
	for _, user := range users {
		enteredAt := user.EnteredAt.In(time.Local)
		hours := int(now.Sub(enteredAt).Hours())
		longestHours = max(longestHours, hours)
		lines = append(lines, fmt.Sprintf(
			"- %s: %s(%s) %s 入室 (%d時間経過)",
			user.Name,
			enteredAt.Format("01月02日"),
			weekdays[enteredAt.Weekday()],
			enteredAt.Format("15:04"),
			hours,
		))
	}

	return r.send(os.Getenv("WEBHOOK_HOUSE_ADMIN_URL"), WebhookPayload{
		Username:  os.Getenv("WEBHOOK_USERNAME"),
		AvatarURL: os.Getenv("WEBHOOK_AVATAR_URL"),
		Content:   fmt.Sprintf("滞在時間が%d時間を超えているメンバーがいます。\n打刻漏れが無いか確認してください。", longestHours),
		Embeds: []Embed{
			{
				Title:       "在室メンバー",
				Description: strings.Join(lines, "\n"),
				Color:       0xF1C40F,
			},
		},
	})
}

func (r *DiscordNoticeRepository) noticeAccess(userName string, accessType string, remainingEntries string) error {
	WEBHOOK_URL := os.Getenv("WEBHOOK_URL")
	WEBHOOK_USERNAME := os.Getenv("WEBHOOK_USERNAME")
	WEBHOOK_AVATAR_URL := os.Getenv("WEBHOOK_AVATAR_URL")

	colorGreen := 0x2ECC71 // 10進数: 3066993
	colorRed := 0xE74C3C   // 10進数: 15158332

	var color int
	if accessType == "入室" {
		color = colorGreen
	} else {
		color = colorRed
	}

	// 現在時刻を取得し、フッター用のテキストを生成
	now := time.Now()
	footerText := fmt.Sprintf(
		"%s(%s) %s",
		now.Format("2006年01月02日"), // YYYY年MM月DD日
		weekdays[now.Weekday()],   // (曜日)
		now.Format("15:04:05"),    // HH:MM:SS
	)

	// 送信するデータ（ペイロード）を作成
	payload := WebhookPayload{
		Username:  WEBHOOK_USERNAME,
		AvatarURL: WEBHOOK_AVATAR_URL,
		Embeds: []Embed{
			{
				Title:       fmt.Sprintf("%sが%sしました", userName, accessType),
				Description: fmt.Sprintf("残り入場回数: %s", remainingEntries),
				Footer: Footer{
					Text: footerText,
				},
				Color: color,
			},
		},
	}

	return r.send(WEBHOOK_URL, payload)
}

// Webhookにペイロードを送信
func (r *DiscordNoticeRepository) send(webhookURL string, payload WebhookPayload) error {
	// ペイロードをJSON形式のバイト配列に変換（マーシャリング）
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("JSONのマーシャリングに失敗しました: %v", err)
	}

	// HTTP POSTリクエストを作成して送信
	req, err := http.NewRequest("POST", webhookURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("リクエストの作成に失敗しました: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("リクエストの送信に失敗しました: %v", err)
	}
	defer resp.Body.Close()

	// レスポンスを表示
	log.Println("[Webhook] ", "Response Status:", resp.Status)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("Webhookがエラーを返しました: %s", resp.Status)
	}

	return nil
}
