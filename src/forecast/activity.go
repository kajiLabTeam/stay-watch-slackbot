// Package forecast は、活動ログから日単位の活動の確率（統合計画の層 1・層 2）を作る。
// DB に依存しない。計算は stay-watch-predict を使う。
package forecast

import (
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/activity"
	"github.com/kajiLabTeam/stay-watch-predict/session"
)

// Hours は 1 日の時間帯の数
const Hours = activity.Hours

// Options は予測の設定
type Options = activity.Options

// DefaultOptions は統合計画の初期値（半減期 8 週、α = β = 1）
var DefaultOptions = activity.DefaultOptions

// OpenDays は開室日の判定。nil なら、すべての日を開室日とみなす
type OpenDays = activity.OpenDays

// ActivityDay は活動（またはグループ）の、ある曜日の確率。
//   - Occurrence：その曜日に活動が起こる確率 r（セッションが 1 つ以上ある日）
//   - Start[H]・End[H]：時間帯 [H:00, H+1:00) にセッションが 1 つ以上始まる・終わる確率
//   - Ongoing[H]：時間帯 [H:00, H+1:00) のうち 20 分以上続けて行われる確率
//
// 1 日に何回も行われる活動も扱う。計算の詳細は stay-watch-predict の activity パッケージ
type ActivityDay = activity.Day

// Activity は活動の曜日 weekday の確率を計算する。logs は活動ごとのログで、
// グループなら所属する活動の分を渡す。today とそれ以降のログは使わない
func Activity(logs [][]session.Log, open OpenDays, today time.Time, weekday time.Weekday, opt Options) ActivityDay {
	return activity.Forecast(logs, open, today, weekday, opt)
}
