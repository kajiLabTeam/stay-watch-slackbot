package model

import (
	"time"

	"gorm.io/gorm"
)

func (l *Log) Create() error {
	if err := db.Create(l).Error; err != nil {
		return err
	}
	return nil
}

// CreateWithUsers は Log と関連する在室・参加ユーザーをトランザクションで一括登録する
func (l *Log) CreateWithUsers(roomUserIDs []uint, participateUserIDs []uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(l).Error; err != nil {
			return err
		}
		for _, uid := range roomUserIDs {
			row := LogsUserRoom{LogID: l.ID, UserID: uid}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		for _, uid := range participateUserIDs {
			row := LogsUserParticipate{LogID: l.ID, UserID: uid}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Log) ReadByID() error {
	if err := db.Preload("Event").Preload("Status").First(l, l.ID).Error; err != nil {
		return err
	}
	return nil
}

func (l *Log) ReadAll() ([]Log, error) {
	var logs []Log
	if err := db.Preload("Event").Preload("Status").Find(&logs).Error; err != nil {
		return logs, err
	}
	return logs, nil
}

// ReadByEventID retrieves logs by event ID
func (l *Log) ReadByEventID() ([]Log, error) {
	var logs []Log
	if err := db.Preload("Status").Where("event_id = ?", l.EventID).Find(&logs).Error; err != nil {
		return logs, err
	}
	return logs, nil
}

// ReadLogsByEventIDAndDateRange retrieves logs by event ID and date range
func ReadLogsByEventIDAndDateRange(eventID uint, startDate, endDate time.Time) ([]Log, error) {
	var logs []Log
	if err := db.Where("event_id = ? AND logs.event_time BETWEEN ? AND ?", eventID, startDate, endDate).
		Preload("Event").
		Preload("Status").
		Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

// ReadLogsByEventIDAndDayOfWeek retrieves logs by event ID and day of week
func ReadLogsByEventIDAndDayOfWeek(eventID uint, dayOfWeek time.Weekday) ([]Log, error) {
	var logs []Log

	// dayOfWeekをMysqlのWEEKDAY関数に合わせて変換 (0=月曜日, ..., 6=日曜日)
	mysqlDayOfWeek := (int(dayOfWeek) + 6) % 7

	// 指定した曜日のログを全て取得
	if err := db.Where("event_id = ? AND WEEKDAY(logs.event_time) = ?", eventID, mysqlDayOfWeek).
		Preload("Event").
		Preload("Status").
		Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

// ReadLogsByEventIDAndDayOfWeekWithWeeks retrieves logs by event ID, day of week, and number of weeks
func ReadLogsByEventIDAndDayOfWeekWithWeeks(eventID uint, dayOfWeek time.Weekday, weeks int) ([]Log, error) {
	var logs []Log

	// dayOfWeekをMysqlのWEEKDAY関数に合わせて変換 (0=月曜日, ..., 6=日曜日)
	mysqlDayOfWeek := (int(dayOfWeek) + 6) % 7

	// 指定した曜日、指定した週数のログを全て取得
	if err := db.Where("event_id = ? AND WEEKDAY(logs.event_time) = ?", eventID, mysqlDayOfWeek).
		Preload("Event").
		Preload("Status").
		Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

// ReadLogsBetween は時刻 [from, to) の活動ログを、ステータスと参加者つきで時刻順に返す
func ReadLogsBetween(from, to time.Time) ([]Log, error) {
	var logs []Log
	if err := db.Where("event_time >= ? AND event_time < ?", from, to).
		Preload("Status").
		Preload("ParticipateUsers").
		Order("event_time").
		Find(&logs).Error; err != nil {
		return logs, err
	}
	return logs, nil
}
