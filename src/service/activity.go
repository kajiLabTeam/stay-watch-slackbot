package service

import (
	"fmt"
	"math"
	"time"

	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
	"github.com/kajiLabTeam/stay-watch-slackbot/prediction"
)

// ActivityProbability は活動名と1時間ごとの発生確率を表す
type ActivityProbability struct {
	EventID       uint      `json:"event_id"`
	ActivityName  string    `json:"activity_name"`
	Probabilities []float64 `json:"probabilities"` // length 24, index = hour (0-23 JST), value = 0.0〜1.0

	// 以下は統合計画の日単位の確率。GET /api/activities/probabilities だけが埋める（board では計算しない）
	Occurrence           *float64  `json:"occurrence,omitempty"`            // その曜日に活動が起こる確率 r
	StartProbabilities   []float64 `json:"start_probabilities,omitempty"`   // length 24, 時間帯 [H:00, H+1:00) に 1 回以上始まる確率
	EndProbabilities     []float64 `json:"end_probabilities,omitempty"`     // length 24, 時間帯 [H:00, H+1:00) に 1 回以上終わる確率
	OngoingProbabilities []float64 `json:"ongoing_probabilities,omitempty"` // length 24, 時間帯 [H:00, H+1:00) のうち 20 分以上続けて行われる確率
}

// ActivityTimeRange は活動の予測時間帯を表す
type ActivityTimeRange struct {
	Start string // "HH:MM"
	End   string // "HH:MM"
}

// calculateWeeks 最初のログから今日までの週数を計算する
func calculateWeeks(logs []model.Log) int {
	if len(logs) == 0 {
		return 0
	}
	oldestLog := logs[0]
	for _, log := range logs {
		if log.EventTime.Before(oldestLog.EventTime) {
			oldestLog = log
		}
	}
	now := lib.NowJST()
	days := int(now.Sub(oldestLog.EventTime).Hours() / 24)
	return (days / 7) + 1
}

// GetActivityProbability イベントごとの活動確率を取得する
func GetActivityProbability(eventID uint, dayOfWeek time.Weekday, targetTime string) (float64, error) {
	// 1. ログを取得
	logs, err := model.ReadLogsByEventIDAndDayOfWeek(eventID, dayOfWeek)
	if err != nil || len(logs) == 0 {
		return 0.0, nil // データ不足時は 0.0 を返す
	}

	// 2. 週数を計算
	weeks := calculateWeeks(logs)

	// 3. Status が "start" のログをフィルタリング（日付付き）
	// DBはJSTなのでそのまま使用（targetTimeもJST）
	var datetimeStrings []string
	for _, log := range logs {
		if log.Status.Name == "start" {
			datetimeStr := log.EventTime.Format("2006-01-02 15:04")
			datetimeStrings = append(datetimeStrings, datetimeStr)
		}
	}

	if len(datetimeStrings) == 0 {
		return 0.0, nil
	}

	// 3. prediction パッケージで確率計算（日付重複を排除）
	probability, err := prediction.GetProbabilityByUniqueDate(datetimeStrings, targetTime, weeks)
	if err != nil {
		return 0.0, err
	}

	return probability, nil
}

// getActivityTimeRange イベントの活動予測時刻範囲を取得する
func getActivityTimeRange(eventID uint, dayOfWeek time.Weekday) (ActivityTimeRange, error) {
	logs, err := model.ReadLogsByEventIDAndDayOfWeek(eventID, dayOfWeek)
	if err != nil || len(logs) == 0 {
		return ActivityTimeRange{Start: "00:00", End: "23:59"}, nil
	}

	weeks := calculateWeeks(logs)

	// start と end のログを分離（DBはJSTなのでそのまま使用）
	var startTimes []string
	var endTimes []string
	for _, log := range logs {
		timeStr := lib.FormatTime(log.EventTime)
		switch log.Status.Name {
		case "start":
			startTimes = append(startTimes, timeStr)
		case "end":
			endTimes = append(endTimes, timeStr)
		}
	}

	startTime := predictTime(startTimes, weeks, "00:00")
	endTime := predictTime(endTimes, weeks, "23:59")

	return ActivityTimeRange{Start: startTime, End: endTime}, nil
}

// predictTime は時刻リストから最尤時刻を予測する。データ不足やエラー時はデフォルト値を返す
func predictTime(times []string, weeks int, defaultTime string) string {
	if len(times) == 0 {
		return defaultTime
	}
	minutes, err := prediction.GetMostLikelyTime(times, weeks)
	if err != nil {
		return defaultTime
	}
	return lib.MinutesToTime(minutes)
}

// getUserActivityEventIDs はユーザーが登録している活動のイベントIDセットを取得する
func getUserActivityEventIDs(userID uint) map[uint]bool {
	eventUser := model.EventUser{UserID: userID}
	eventUsers, err := eventUser.ReadByUserID()
	if err != nil {
		return make(map[uint]bool)
	}

	eventIDs := make(map[uint]bool)
	for _, eu := range eventUsers {
		eventIDs[eu.EventID] = true
	}

	return eventIDs
}

// filterByCommonActivities は受信者と共通の活動を持つユーザーをフィルタリングする（OR条件）
func filterByCommonActivities(candidates []model.User, receiverActivityEventIDs map[uint]bool, receiverUserID uint) []model.User {
	var filtered []model.User

	for _, candidate := range candidates {
		// 受信者自身は除外
		if candidate.ID == receiverUserID {
			continue
		}

		// 候補者の活動イベントIDを取得
		candidateEventIDs := getUserActivityEventIDs(candidate.ID)

		// 共通の活動があるかチェック（OR条件）
		hasCommonActivity := false
		for eventID := range candidateEventIDs {
			if receiverActivityEventIDs[eventID] {
				hasCommonActivity = true
				break
			}
		}

		if hasCommonActivity {
			filtered = append(filtered, candidate)
		}
	}

	return filtered
}

// extractStartDatetimes は "start" ステータスのログからJST日時文字列を抽出する
func extractStartDatetimes(logs []model.Log) []string {
	var datetimeStrings []string
	for _, log := range logs {
		if log.Status.Name == "start" {
			datetimeStrings = append(datetimeStrings, log.EventTime.Format("2006-01-02 15:04"))
		}
	}
	return datetimeStrings
}

// calcHourlyProbabilities は各時間帯（JST 0〜23時）の確率を計算する
// H時 = CDF(H:30) - CDF((H-1):30) で (H-1):30〜H:30 の確率密度合計を求める。
// CDFは日をまたいで循環しないため、0時のみ「全体 - CDF(23:30) + CDF(00:30)」として
// 23:30〜翌00:30の日付境界をまたぐ区間を求める。
//
// クラスタリングは重い処理なのでモデルを1度だけ構築し、24時刻ぶんのCDF評価に使い回す
func calcHourlyProbabilities(datetimeStrings []string, weeks int) []float64 {
	probModel, err := prediction.NewProbabilityModelFromDatetimes(datetimeStrings)
	if err != nil {
		return make([]float64, 24)
	}

	// HH:30（H = 0〜23）の24点のCDFを求める。各時間帯の確率はこの差分で得られる
	cdf := make([]float64, 24)
	for hour := 0; hour < 24; hour++ {
		value, err := probModel.Probability(fmt.Sprintf("%02d:30", hour), weeks)
		if err != nil {
			return make([]float64, 24)
		}
		cdf[hour] = value
	}
	total := probModel.TotalWeight(weeks)

	probabilities := make([]float64, 24)
	probabilities[0] = clampHourProbability(total - cdf[23] + cdf[0])
	for hour := 1; hour < 24; hour++ {
		probabilities[hour] = clampHourProbability(cdf[hour] - cdf[hour-1])
	}
	return probabilities
}

// clampHourProbability は時間帯確率を 0.0〜1.0 の範囲に丸める
func clampHourProbability(prob float64) float64 {
	if math.IsNaN(prob) || math.IsInf(prob, 0) || prob < 0 {
		return 0.0
	}
	if prob > 1.0 {
		return 1.0
	}
	return prob
}

// calcEventProbability はイベント1件分の活動確率を計算する
func calcEventProbability(ev model.Event, dayOfWeek time.Weekday) ActivityProbability {
	logs, err := model.ReadLogsByEventIDAndDayOfWeek(ev.ID, dayOfWeek)
	if err != nil || len(logs) == 0 {
		return ActivityProbability{EventID: ev.ID, ActivityName: ev.Name, Probabilities: make([]float64, 24)}
	}

	weeks := calculateWeeks(logs)
	datetimeStrings := extractStartDatetimes(logs)
	if len(datetimeStrings) == 0 {
		return ActivityProbability{EventID: ev.ID, ActivityName: ev.Name, Probabilities: make([]float64, 24)}
	}

	return ActivityProbability{
		EventID:       ev.ID,
		ActivityName:  ev.Name,
		Probabilities: calcHourlyProbabilities(datetimeStrings, weeks),
	}
}

// GetAllActivityProbabilities は全活動の1時間ごとの発生確率を取得する
// 各時間帯（JST H時）について、(H-1):30〜H:30 の範囲の確率密度合計を計算する
// 例: 12時の場合、CDF(12:30) - CDF(11:30) で 11:30〜12:30 の確率を求める
func GetAllActivityProbabilities(dayOfWeek time.Weekday) ([]ActivityProbability, error) {
	event := model.Event{}
	events, err := event.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read events: %w", err)
	}

	var results []ActivityProbability
	for _, ev := range events {
		results = append(results, calcEventProbability(ev, dayOfWeek))
	}
	return results, nil
}

// getUserActivityTags はユーザーが登録している活動名のリストを取得する
func getUserActivityTags(userID uint) ([]string, error) {
	eventUser := model.EventUser{UserID: userID}
	eventUsers, err := eventUser.ReadByUserID()
	if err != nil {
		// エラー時は空配列を返して処理を継続
		return []string{}, nil
	}

	var tags []string
	for _, eu := range eventUsers {
		tags = append(tags, eu.Event.Name)
	}

	return tags, nil
}
