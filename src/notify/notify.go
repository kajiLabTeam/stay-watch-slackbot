// Package notify は、通知（GET /notification）で送る活動の選び方と文面を決める。
// DB に依存しない。
package notify

import (
	"fmt"
	"sort"
	"time"
)

// Candidate は 1 つの活動（またはグループ）の、0〜23 時の各時間帯の成立スコアと、関心のあるユーザ
type Candidate struct {
	Name       string
	Scores     []float64
	Interested []uint
}

// Pick はユーザ 1 人に送る活動と時間帯 [Start, End) 時
type Pick struct {
	UserID     uint
	Name       string
	Start, End int
	Score      float64
}

// Choose は、ユーザごとに関心のある候補のうち、スコアの最大が最も大きいものを選ぶ（ユーザ ID 順）。
// その最大がしきい値未満のユーザは含めない。同じスコアなら、先に並んでいる候補を選ぶ
func Choose(cands []Candidate, threshold float64) []Pick {
	best := map[uint]Pick{}
	for _, c := range cands {
		start, end, max, ok := BestRange(c.Scores, threshold)
		if !ok {
			continue
		}
		for _, id := range c.Interested {
			if cur, seen := best[id]; seen && cur.Score >= max {
				continue
			}
			best[id] = Pick{UserID: id, Name: c.Name, Start: start, End: end, Score: max}
		}
	}
	out := make([]Pick, 0, len(best))
	for _, p := range best {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
	return out
}

// BestRange は、スコアが最大の時間帯から前後に、しきい値以上が続く範囲 [start, end) 時と、その最大を返す。
// 最大がしきい値未満（または 0）なら ok = false
func BestRange(scores []float64, threshold float64) (start, end int, max float64, ok bool) {
	peak := -1
	for h, s := range scores {
		if peak < 0 || s > scores[peak] {
			peak = h
		}
	}
	if peak < 0 || scores[peak] <= 0 || scores[peak] < threshold {
		return 0, 0, 0, false
	}
	start, end = peak, peak+1
	for start > 0 && scores[start-1] >= threshold {
		start--
	}
	for end < len(scores) && scores[end] >= threshold {
		end++
	}
	return start, end, scores[peak], true
}

// Line は「明日 16〜18 時にカタンができそう」の 1 行
func Line(dayLabel string, p Pick) string {
	return fmt.Sprintf("%s %d〜%d 時に%sができそう", dayLabel, p.Start, p.End, p.Name)
}

var weekdayNames = [...]string{"日曜", "月曜", "火曜", "水曜", "木曜", "金曜", "土曜"}

// DayLabel は文面の日の呼び方。weekday が now の翌日の曜日なら「明日」、そうでなければ「月曜」など
func DayLabel(weekday time.Weekday, now time.Time) string {
	if weekday == now.AddDate(0, 0, 1).Weekday() {
		return "明日"
	}
	return weekdayNames[weekday]
}
