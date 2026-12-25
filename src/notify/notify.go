// Package notify は、通知（GET /notification）で送る活動の選び方と文面を決める。
// DB に依存しない。
package notify

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Candidate は 1 つの活動（またはグループ）の、0〜23 時の各時間帯の成立スコアと、関心のあるユーザ
type Candidate struct {
	Name       string
	Scores     []float64
	Interested []Member
}

// Member は関心のあるユーザ 1 人。Presence は 0〜23 時の各時間帯の在室確率
type Member struct {
	ID       uint
	Name     string
	Presence []float64
}

// Pick はユーザ 1 人に送る活動と時間帯 [Start, End) 時。
// With は一緒にできそうな人（本人以外の関心者で、その時間帯のどこかで在室確率がしきい値以上の人）の名前。
// 在室確率の高い順
type Pick struct {
	UserID     uint
	Name       string
	Start, End int
	Score      float64
	With       []string
}

// Choose は、ユーザごとに関心のある候補のうち、スコアの最大が最も大きいものを選ぶ（ユーザ ID 順）。
// その最大がしきい値 threshold 未満のユーザは含めない。同じスコアなら、先に並んでいる候補を選ぶ。
// likely は、一緒にできそうな人とみなす在室確率の下限
func Choose(cands []Candidate, threshold, likely float64) []Pick {
	best := map[uint]Pick{}
	for _, c := range cands {
		start, end, max, ok := BestRange(c.Scores, threshold)
		if !ok {
			continue
		}
		for _, m := range c.Interested {
			if cur, seen := best[m.ID]; seen && cur.Score >= max {
				continue
			}
			best[m.ID] = Pick{UserID: m.ID, Name: c.Name, Start: start, End: end, Score: max,
				With: companions(c.Interested, m.ID, start, end, likely)}
		}
	}
	out := make([]Pick, 0, len(best))
	for _, p := range best {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
	return out
}

// companions は self 以外の関心者のうち、[start, end) 時のどこかで在室確率が likely 以上の人の名前（高い順）
func companions(ms []Member, self uint, start, end int, likely float64) []string {
	type cand struct {
		name string
		p    float64
	}
	var cs []cand
	for _, m := range ms {
		if m.ID == self {
			continue
		}
		var p float64
		for h := start; h < end && h < len(m.Presence); h++ {
			p = math.Max(p, m.Presence[h])
		}
		if p >= likely {
			cs = append(cs, cand{m.Name, p})
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].p > cs[j].p })
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.name
	}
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

// Line は「明日 16〜18 時にカタンができそう（一緒にできそう：tada、enami）」の 1 行。
// 一緒にできそうな人がいなければ、括弧の部分は付けない
func Line(dayLabel string, p Pick) string {
	s := fmt.Sprintf("%s %d〜%d 時に%sができそう", dayLabel, p.Start, p.End, p.Name)
	if len(p.With) > 0 {
		s += "（一緒にできそう：" + strings.Join(p.With, "、") + "）"
	}
	return s
}

var weekdayNames = [...]string{"日曜", "月曜", "火曜", "水曜", "木曜", "金曜", "土曜"}

// DayLabel は文面の日の呼び方。weekday が now の翌日の曜日なら「明日」、そうでなければ「月曜」など
func DayLabel(weekday time.Weekday, now time.Time) string {
	if weekday == now.AddDate(0, 0, 1).Weekday() {
		return "明日"
	}
	return weekdayNames[weekday]
}
