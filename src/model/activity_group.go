package model

import (
	"github.com/kajiLabTeam/stay-watch-slackbot/board"
	"gorm.io/gorm"
)

// ActivityGroup は活動のグループ（「遊び」「ボドゲ」「Switch」など）を表す。
// グループの 1 日は、所属する活動のセッションをすべて合わせたものとして数える。
// 活動は複数のグループに属せる。
type ActivityGroup struct {
	gorm.Model
	Name      string  `gorm:"type:varchar(255);uniqueIndex;not null"`
	SortOrder int     `gorm:"not null;default:0"`
	Events    []Event `gorm:"many2many:activity_group_events;"`
}

// activityGroupSeed は初期データのグループ。gameTypes の分類を持つ活動を所属させる
type activityGroupSeed struct {
	name      string
	sortOrder int
	gameTypes []string
}

// activityGroupSeeds は統合計画で決めた初期データ。名前は board パッケージの定数で、
// board・schedule の API はこの名前でグループの種類（遊び全体・デジタル・アナログ）を見分ける。
// 遊び = GameType が設定されたすべての活動、ボドゲ = analog、Switch = digital
var activityGroupSeeds = []activityGroupSeed{
	{name: board.GroupPlay, sortOrder: 1, gameTypes: []string{"digital", "analog"}},
	{name: board.GroupAnalog, sortOrder: 2, gameTypes: []string{"analog"}},
	{name: board.GroupDigital, sortOrder: 3, gameTypes: []string{"digital"}},
}

// seedActivityGroups は初期データのグループがなければ作り、その時点の該当する活動を所属させる。
// すでにあるグループには触れない（作成後の編集を上書きしないため）
func seedActivityGroups() error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, s := range activityGroupSeeds {
			var count int64
			if err := tx.Unscoped().Model(&ActivityGroup{}).Where("name = ?", s.name).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			var events []Event
			if err := tx.Joins("JOIN game_types ON game_types.id = events.game_type_id").
				Where("game_types.name IN ?", s.gameTypes).
				Find(&events).Error; err != nil {
				return err
			}
			group := ActivityGroup{Name: s.name, SortOrder: s.sortOrder, Events: events}
			if err := tx.Create(&group).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ReadAll は全グループを所属する活動つきで表示順に取得する
func (g *ActivityGroup) ReadAll() ([]ActivityGroup, error) {
	var groups []ActivityGroup
	err := db.Preload("Events", func(tx *gorm.DB) *gorm.DB { return tx.Order("events.id") }).
		Order("sort_order, id").
		Find(&groups).Error
	return groups, err
}

// ReadByID は ID でグループを所属する活動つきで取得する
func (g *ActivityGroup) ReadByID() error {
	return db.Preload("Events").First(g, g.ID).Error
}
