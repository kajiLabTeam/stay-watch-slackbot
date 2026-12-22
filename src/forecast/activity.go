// Package forecast は、活動ログから日単位の活動の確率（統合計画の層 1・層 2）を作る。
// DB に依存しない。計算は stay-watch-predict を使う。
package forecast

import (
	"math"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/days"
	"github.com/kajiLabTeam/stay-watch-predict/gmm"
	"github.com/kajiLabTeam/stay-watch-predict/rate"
	"github.com/kajiLabTeam/stay-watch-predict/session"
)

// Hours は 1 日の時間帯の数
const Hours = 24

// Options は予測の設定
type Options struct {
	Weighting days.Weighting
	Prior     rate.Prior
}

// DefaultOptions は統合計画の初期値（半減期 8 週、α = β = 1）
var DefaultOptions = Options{
	Weighting: days.HalfLife{Weeks: days.DefaultHalfLifeWeeks},
	Prior:     rate.DefaultPrior,
}

// OpenDays は開室日の判定。nil なら、すべての日を開室日とみなす
type OpenDays func(day time.Time) bool

// ActivityDay は活動（またはグループ）の、ある曜日の確率
type ActivityDay struct {
	// Occurrence はその曜日に活動が起こる確率 r（セッションが 1 つ以上ある日）
	Occurrence float64
	// Start[H] は時間帯 [H:00, H+1:00) に始まる確率 r·(F開始(H+1) − F開始(H))
	Start []float64
	// Ongoing[H] は時間帯 H に行っている確率。r·max(0, F開始 − F終了) を窓の 10 分刻み 6 点で平均
	Ongoing []float64
	// Intervals は today より前の日ごとのセッション（グループは合成済み）
	Intervals []session.Interval
}

// Activity は活動の曜日 weekday の確率を計算する。logs は活動ごとのログで、
// グループなら所属する活動の分を渡す。today とそれ以降のログは使わない
func Activity(logs [][]session.Log, open OpenDays, today time.Time, weekday time.Weekday, opt Options) ActivityDay {
	today = days.Of(today)
	res := ActivityDay{Start: make([]float64, Hours), Ongoing: make([]float64, Hours)}

	var all []session.Interval
	var first time.Time
	for _, ls := range logs {
		var past []session.Log
		for _, l := range ls {
			if d := days.Of(l.Time); d.Before(today) {
				past = append(past, l)
				if first.IsZero() || d.Before(first) {
					first = d
				}
			}
		}
		all = append(all, session.Split(session.Build(past))...)
	}
	merged := session.Merge(all)
	for _, iv := range merged {
		if iv.Day.Before(today) {
			res.Intervals = append(res.Intervals, iv)
		}
	}
	if first.IsZero() {
		res.Occurrence = 0
		return res
	}

	var closed days.Set
	if open != nil {
		closed = days.Set{}
		for d := first; d.Before(today); d = d.AddDate(0, 0, 1) {
			if !open(d) {
				closed.Add(d)
			}
		}
	}
	openDays := days.OnWeekday(days.Open(first, today, closed), weekday)
	isOpen := days.NewSet(openDays...)

	occurred := days.Set{}
	var starts, ends []float64
	for _, iv := range res.Intervals {
		if isOpen.Has(iv.Day) {
			occurred.Add(iv.Day)
			starts = append(starts, iv.Start)
			ends = append(ends, iv.End)
		}
	}
	r := rate.Rate(rate.Observe(openDays, occurred, today, opt.Weighting), opt.Prior)
	res.Occurrence = r
	fs, err := gmm.Fit(starts)
	if err != nil {
		// その曜日に一度も行われていない：時刻に関わる量はすべて 0
		return res
	}
	fe, _ := gmm.Fit(ends)
	for h := range Hours {
		res.Start[h] = clamp01(r * (fs.CDF(float64(h*60+60)) - fs.CDF(float64(h*60))))
		var sum float64
		for i := range 6 {
			t := float64(h*60 + i*10)
			sum += math.Max(0, fs.CDF(t)-fe.CDF(t))
		}
		res.Ongoing[h] = clamp01(r * sum / 6)
	}
	return res
}

func clamp01(x float64) float64 { return math.Min(1, math.Max(0, x)) }
