// Package board は、board（ダッシュボード）と schedule（PC・モバイル）の API で、
// 何をどの順に出すかを決める。DB に依存しない。
package board

import (
	"fmt"
	"sort"
	"strconv"
	"time"
)

// グループ名。初期データ（model の activityGroupSeeds）の名前で、種類を見分けるのに使う
const (
	GroupPlay    = "遊び"     // 遊び全体
	GroupDigital = "Switch" // デジタルゲーム
	GroupAnalog  = "ボドゲ"    // アナログゲーム
)

// Kind はグループの種類。応答のどのフィールドに入るかを表す
type Kind int

const (
	KindNone Kind = iota
	KindPlay
	KindDigital
	KindAnalog
)

// KindOf はグループ名から種類を返す。初期データ以外の名前は KindNone
func KindOf(groupName string) Kind {
	switch groupName {
	case GroupPlay:
		return KindPlay
	case GroupDigital:
		return KindDigital
	case GroupAnalog:
		return KindAnalog
	}
	return KindNone
}

// Top は、score が floor 以上のものを高い順に n 件まで返す。同じスコアなら元の順を保つ
func Top[T any](items []T, score func(T) float64, n int, floor float64) []T {
	out := make([]T, 0, len(items))
	for _, it := range items {
		if score(it) >= floor && score(it) > 0 {
			out = append(out, it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return score(out[i]) > score(out[j]) })
	if n >= 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

// Likely は、p が threshold 以上のものを p の高い順に返す（参加できそうな人、在室していそうな人）
func Likely[T any](items []T, p func(T) float64, threshold float64) []T {
	out := make([]T, 0, len(items))
	for _, it := range items {
		if p(it) >= threshold {
			out = append(out, it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return p(out[i]) > p(out[j]) })
	return out
}

// ScheduleWeekday は schedule の weekday パラメータ（0 = 月曜 … 4 = 金曜）を曜日にする。
// 空なら、今日が平日なら今日、土日なら次の月曜
func ScheduleWeekday(param string, now time.Time) (time.Weekday, error) {
	if param == "" {
		if w := now.Weekday(); w >= time.Monday && w <= time.Friday {
			return w, nil
		}
		return time.Monday, nil
	}
	n, err := strconv.Atoi(param)
	if err != nil || n < 0 || n > 4 {
		return 0, fmt.Errorf("weekday must be 0 (Monday) to 4 (Friday): %q", param)
	}
	return time.Weekday(n + 1), nil
}
