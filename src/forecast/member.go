package forecast

import (
	"math"

	"github.com/kajiLabTeam/stay-watch-predict/rate"
	"github.com/kajiLabTeam/stay-watch-predict/score"
)

// PersonToday は backend の予測（/prediction/day と /prediction/remaining/visit）から得た 1 人分の情報
type PersonToday struct {
	// Rate・VisitCDF・DepartureCDF は今日の曜日の予測。CDF は 10 分刻み 144 点（nil はデータなし）
	Rate                   float64
	VisitCDF, DepartureCDF []float64
	// Arrived・InRoom・LeftAt は今日の状況。LeftAt は今日来て今は退室しているときの退室時刻（分）
	Arrived, InRoom bool
	LeftAt          *float64
	// Return は今日来て今は退室しているとき、今日のうちに戻ってくる確率（backend の returnProbability）
	Return *float64
	// Remaining はまだ来ていないとき、これから来る確率
	Remaining *float64
}

// Member は今日の状況から、成立スコアに使うメンバーの状態を決める。
// まだ来ていない人は、これから来る確率が absentThreshold 未満なら「もう来ない」とする
func Member(p PersonToday, now, absentThreshold float64) score.Member {
	m := score.Member{R: p.Rate, Visit: Interp(p.VisitCDF), Depart: Interp(p.DepartureCDF)}
	switch {
	case p.InRoom:
		m.State = score.InRoom
	case p.Arrived:
		m.State = score.SteppedOut
		// 戻る確率が取れないとき（古い backend）は、事前分布の平均（0.2）とする
		m.Return = rate.Rate(nil, rate.DefaultPrior)
		if p.Return != nil {
			m.Return = *p.Return
		}
	case p.Remaining != nil && *p.Remaining < absentThreshold:
		m.State = score.NotComing
	default:
		m.State = score.NotArrived
	}
	return m
}

// MemberTomorrow は、今日の状況を使わない（翌日以降の）メンバーの状態。通知に使う
func MemberTomorrow(p PersonToday) score.Member {
	return score.Member{State: score.Tomorrow, R: p.Rate, Visit: Interp(p.VisitCDF), Depart: Interp(p.DepartureCDF)}
}

// Interp は 10 分刻みの点列を、線形補間した CDF にする。nil なら nil
func Interp(points []float64) score.CDF {
	if len(points) == 0 {
		return nil
	}
	return func(t float64) float64 {
		x := t / 10
		if x <= 0 {
			return points[0]
		}
		last := len(points) - 1
		if x >= float64(last) {
			// 最後の点（23:50）以降は 1 に向けて補間する
			return math.Min(1, points[last]+(1-points[last])*(x-float64(last)))
		}
		i := int(x)
		f := x - float64(i)
		return points[i]*(1-f) + points[i+1]*f
	}
}
