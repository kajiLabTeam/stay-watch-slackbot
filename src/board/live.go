package board

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// MinOngoing は「その時間帯に遊びが行われた」とみなす、続けて行われた長さ（分）。
// 予測の「実施中」（stay-watch-predict の activity.MinOngoing）と同じ 20 分
const MinOngoing = 20.0

// PlayLevel は遊びの実施中の確率 p を帯の段（0〜len(cuts)）にする。cuts は昇順の区切りで、
// p 以上の区切りの数が段になる（既定 0.10・0.20・0.30 なら 0〜3）
func PlayLevel(p float64, cuts []float64) int {
	n := 0
	for _, c := range cuts {
		if p >= c {
			n++
		}
	}
	return n
}

// Log は今日の活動ログ 1 件（DB に依存しない形）。Minute は 0 時からの分
type Log struct {
	EventID      uint
	Minute       float64
	Status       string // start, end, pose
	Participants []uint
}

// Session は今日のセッション 1 つ。Open なら今も続いていて、End は now
type Session struct {
	EventID      uint
	Start, End   float64
	Open         bool
	Participants []uint
}

// Sessions は今日のログから、活動ごとのセッションを作る。
//   - start で始まり、end で終わる。すでに続いているときの start は、続きとして扱う
//   - pose（中断）は無視し、続いているものとする
//   - 終了の記録がないセッションは、今（now）も続いているものとする（その日の終わりまで）
//   - 続いている間のログの参加者を、すべて参加者とする（途中で加わった人も含む）
//   - 始まりのない end・pose は、始まりが分からないので使わない
func Sessions(logs []Log, now float64) []Session {
	sorted := append([]Log(nil), logs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Minute < sorted[j].Minute })
	open := map[uint]*Session{}
	seen := map[uint]map[uint]bool{}
	var out []Session
	add := func(s *Session, users []uint) {
		if seen[s.EventID] == nil {
			seen[s.EventID] = map[uint]bool{}
		}
		for _, u := range users {
			if !seen[s.EventID][u] {
				seen[s.EventID][u] = true
				s.Participants = append(s.Participants, u)
			}
		}
	}
	for _, l := range sorted {
		if l.Minute > now {
			continue
		}
		s := open[l.EventID]
		switch l.Status {
		case "start":
			if s == nil {
				s = &Session{EventID: l.EventID, Start: l.Minute}
				open[l.EventID] = s
				seen[l.EventID] = nil
			}
			add(s, l.Participants)
		case "end":
			if s == nil {
				continue
			}
			add(s, l.Participants)
			s.End = l.Minute
			out = append(out, *s)
			delete(open, l.EventID)
		default:
			if s != nil {
				add(s, l.Participants)
			}
		}
	}
	for _, s := range open {
		s.End, s.Open = now, true
		out = append(out, *s)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].EventID < out[j].EventID
	})
	return out
}

// Ongoing は、今も続いているセッションを始まった順に返す
func Ongoing(ss []Session) []Session {
	var out []Session
	for _, s := range ss {
		if s.Open {
			out = append(out, s)
		}
	}
	return out
}

// PlayedIn は、セッション（活動をまたいで重なりを 1 つにまとめる）が、時間帯 [h:00, h+1:00) のうち
// MinOngoing 分以上続けて行われていたかを返す
func PlayedIn(ss []Session, h int) bool {
	type span struct{ s, e float64 }
	spans := make([]span, 0, len(ss))
	for _, s := range ss {
		spans = append(spans, span{s.Start, s.End})
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].s < spans[j].s })
	lo, hi := float64(h*60), float64(h*60+60)
	var merged []span
	for _, sp := range spans {
		if n := len(merged); n > 0 && sp.s <= merged[n-1].e {
			merged[n-1].e = math.Max(merged[n-1].e, sp.e)
			continue
		}
		merged = append(merged, sp)
	}
	for _, m := range merged {
		if math.Min(m.e, hi)-math.Max(m.s, lo) >= MinOngoing {
			return true
		}
	}
	return false
}

// NoticeConfig は通知を出す条件の設定
type NoticeConfig struct {
	// Threshold はその時間帯の遊びの実施中の確率の下限（既定 0.30。帯の最も濃い段と同じ）
	Threshold float64
	// WindowMinutes は、時間帯の初め（H:00）から何分までに判定するか。これより後には出さない
	WindowMinutes int
	// FirstHour・LastHour は通知を出す時間帯の範囲（ダッシュボードの時間帯と同じ 11〜19 時）
	FirstHour, LastHour int
}

// NoticeCheck は、ある時刻に通知を出すかどうかの判定に使う今日の状況
type NoticeCheck struct {
	Hour, Minute int
	// Play はその時間帯の遊びの実施中の確率（予測）
	Play float64
	// PlayedBefore は前の時間帯に遊びが行われていたか、PlayingNow は今遊びが行われているか（実績）
	PlayedBefore, PlayingNow bool
	// AlreadyToday は今日すでに通知を判定済み（出した、または「なし」の期間に出すはずだった）か
	AlreadyToday bool
}

// Due は、その時刻に通知を出すかどうかを返す。1 日 1 回まで、時間帯の初めの WindowMinutes 分のうちだけ、
// 遊びの実施中の確率が Threshold 以上で、まだ遊びが行われていない（前の時間帯にも今も）ときに出す
func (c NoticeConfig) Due(x NoticeCheck) bool {
	switch {
	case x.AlreadyToday:
		return false
	case x.Hour < c.FirstHour || x.Hour > c.LastHour:
		return false
	case x.Minute >= c.WindowMinutes:
		return false
	case x.Play < c.Threshold:
		return false
	case x.PlayedBefore || x.PlayingNow:
		return false
	}
	return true
}

// NoticeID は通知の ID（日付と時間帯。例 "2027-01-05T16"）
func NoticeID(date time.Time, hour int) string {
	return fmt.Sprintf("%sT%02d", date.Format(time.DateOnly), hour)
}

// Clock は分を "HH:MM" にする
func Clock(m float64) string {
	t := (int(m)%1440 + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", t/60, t%60)
}
