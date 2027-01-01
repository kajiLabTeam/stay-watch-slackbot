package model

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

// BoardNotice はダッシュボードの通知の判定の記録。1 日（JST）に 1 件まで。
// 通知「なし」の期間も、出すはずだった日時を Fired = false で残す（あり・なしの効果を比べるため）
type BoardNotice struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	// Date は判定した日（JST、YYYY-MM-DD）
	Date string `gorm:"type:varchar(10);uniqueIndex;not null" json:"date"`
	// Hour は通知の時間帯（時、JST）
	Hour int `json:"hour"`
	// Fired は通知「あり」で実際に出したか。false は「なし」の期間で、出すはずだった
	Fired bool `json:"fired"`
	// PlayProbability はその時間帯の遊びの実施中の確率（予測）
	PlayProbability float64 `json:"playProbability"`
}

// BoardNotifySwitch は通知のあり・なしの切り替えの記録。最新の 1 件が今の状態
type BoardNotifySwitch struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Enabled   bool      `json:"enabled"`
}

// ReadBoardNoticeByDate は日 date（YYYY-MM-DD）の通知の記録を返す。なければ nil
func ReadBoardNoticeByDate(date string) (*BoardNotice, error) {
	var n BoardNotice
	err := db.Where("date = ?", date).First(&n).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// CreateBoardNotice は通知の記録を作る。同じ日の記録がすでにあればエラー（一意制約）
func CreateBoardNotice(n *BoardNotice) error {
	return db.Create(n).Error
}

// ReadBoardNotices は通知の記録をすべて日付順に返す
func ReadBoardNotices() ([]BoardNotice, error) {
	var ns []BoardNotice
	err := db.Order("date").Find(&ns).Error
	return ns, err
}

// ReadLatestBoardNotifySwitch は最新の切り替えの記録を返す。まだ一度も切り替えていなければ nil
func ReadLatestBoardNotifySwitch() (*BoardNotifySwitch, error) {
	var s BoardNotifySwitch
	err := db.Order("id desc").First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// CreateBoardNotifySwitch は切り替えを記録する
func CreateBoardNotifySwitch(enabled bool) (*BoardNotifySwitch, error) {
	s := &BoardNotifySwitch{Enabled: enabled}
	if err := db.Create(s).Error; err != nil {
		return nil, err
	}
	return s, nil
}

// ReadBoardNotifySwitches は切り替えの記録をすべて古い順に返す
func ReadBoardNotifySwitches() ([]BoardNotifySwitch, error) {
	var ss []BoardNotifySwitch
	err := db.Order("id").Find(&ss).Error
	return ss, err
}
