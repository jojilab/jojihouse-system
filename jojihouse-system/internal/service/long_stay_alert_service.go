package service

import (
	"jojihouse-system/internal/model"
	"jojihouse-system/internal/repository"
	"log"
	"sort"
	"time"
)

const (
	// この時間を超えて在室しているユーザーがいれば打刻漏れを疑う
	longStayThreshold = 24 * time.Hour
	// 前回の通知からこの時間が経つまでは再度通知しない
	longStayAlertInterval = 24 * time.Hour
	// 在室ユーザーを確認する間隔
	longStayCheckInterval = 10 * time.Minute
)

// 長時間滞在しているユーザーがいることをハウス管理者に通知するサービス
type LongStayAlertService struct {
	currentUsersRepository  *repository.CurrentUsersRepository
	discordNoticeRepository *repository.DiscordNoticeRepository

	// 最後に通知した時刻(メモリ上にのみ保持するので、再起動するとリセットされる)
	lastNotifiedAt time.Time
}

func NewLongStayAlertService(
	currentUsersRepository *repository.CurrentUsersRepository,
	discordNoticeRepository *repository.DiscordNoticeRepository,
) *LongStayAlertService {
	return &LongStayAlertService{
		currentUsersRepository:  currentUsersRepository,
		discordNoticeRepository: discordNoticeRepository,
	}
}

// 定期的に在室ユーザーを確認する(戻らないのでgoroutineで呼ぶこと)
func (s *LongStayAlertService) Run() {
	s.check(time.Now())

	ticker := time.NewTicker(longStayCheckInterval)
	defer ticker.Stop()
	for now := range ticker.C {
		s.check(now)
	}
}

func (s *LongStayAlertService) check(now time.Time) {
	users, err := s.currentUsersRepository.GetCurrentUsers()
	if err != nil {
		log.Printf("[LongStayAlertService] Failed to get current users: %v", err)
		return
	}

	if !s.shouldNotify(users, now) {
		return
	}

	// 入室が早い順に並べる
	sort.Slice(users, func(i, j int) bool {
		return users[i].EnteredAt.Before(users[j].EnteredAt)
	})

	// 失敗した場合は通知時刻を更新せず、次回の確認で再送する
	err = s.discordNoticeRepository.NoticeLongStay(users, now)
	if err != nil {
		log.Printf("[LongStayAlertService] Failed to send alert: %v", err)
		return
	}

	s.lastNotifiedAt = now
	log.Println("[LongStayAlertService] Alert sent successfully")
}

// 長時間滞在しているユーザーが1人でもいて、前回の通知から十分に時間が経っているか
func (s *LongStayAlertService) shouldNotify(users []model.CurrentUser, now time.Time) bool {
	if now.Sub(s.lastNotifiedAt) < longStayAlertInterval {
		return false
	}

	for _, user := range users {
		if now.Sub(user.EnteredAt) > longStayThreshold {
			return true
		}
	}
	return false
}
