package service

import (
	"jojihouse-system/internal/model"
	"testing"
	"time"
)

func TestShouldNotify(t *testing.T) {
	now := time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }

	tests := []struct {
		name           string
		enteredAt      []time.Time
		lastNotifiedAt time.Time
		want           bool
	}{
		{"在室者なし", nil, time.Time{}, false},
		{"ちょうど24時間", []time.Time{ago(24 * time.Hour)}, time.Time{}, false},
		{"1人でも24時間超え", []time.Time{ago(time.Hour), ago(24*time.Hour + time.Second)}, time.Time{}, true},
		{"前回の通知から24時間未満", []time.Time{ago(47 * time.Hour)}, ago(24*time.Hour - time.Second), false},
		{"前回の通知から24時間経過", []time.Time{ago(48 * time.Hour)}, ago(24 * time.Hour), true},
		{"前回の通知から24時間経過したが24時間超えなし", []time.Time{ago(time.Hour)}, ago(24 * time.Hour), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var users []model.CurrentUser
			for i, enteredAt := range tt.enteredAt {
				users = append(users, model.CurrentUser{UserID: i + 1, EnteredAt: enteredAt})
			}

			s := &LongStayAlertService{lastNotifiedAt: tt.lastNotifiedAt}
			if got := s.shouldNotify(users, now); got != tt.want {
				t.Errorf("shouldNotify() = %v, want %v", got, tt.want)
			}
		})
	}
}
