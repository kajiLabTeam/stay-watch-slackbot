package service

import (
	"log"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/score"
	"github.com/kajiLabTeam/stay-watch-slackbot/config"
	"github.com/kajiLabTeam/stay-watch-slackbot/forecast"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
	"github.com/kajiLabTeam/stay-watch-slackbot/notify"
)

// 通知（GET /notification）は、対象の曜日（既定は翌日）の各時間帯の成立スコアで、送る活動を選ぶ。
//
//   - 成立スコア = P(関心者の在室人数 ≥ 最低人数) × その時間帯に 20 分以上続けて行っている確率。
//     board の hours[].scores と同じ計算。ただし在室確率は、今日の状況を使わず、
//     backend の曜日の予測（/prediction/day）から求める（score.Tomorrow）
//   - 対象は、個別の活動と、グループ（遊び・ボドゲ・Switch など）
//   - ユーザごとに、関心のある活動・グループのうち、スコアが最大のものを 1 つ選ぶ。
//     その最大がしきい値（NOTIFY_SCORE_THRESHOLD、既定 0.5）未満なら送らない
//   - 文面は「明日 16〜18 時にカタンができそう（一緒にできそう：tada、enami）」の 1 行。
//     時間帯は、最大の時間帯から前後に、しきい値以上が続く範囲。一緒にできそうな人は、本人以外の関心者で、
//     その時間帯のどこかで在室確率が 0.5 以上（board の likelyMembers と同じ基準）の人

// Notification は 1 人に送る通知
type Notification struct {
	User    model.User
	Message string
}

// NotifyByScore は、曜日 weekday について通知するユーザと文面を返す（ユーザ ID 順）。
// dayLabel は文面の日の呼び方（「明日」「月曜」など。notify.DayLabel で作る）
func NotifyByScore(weekday time.Weekday, dayLabel string) ([]Notification, error) {
	var e model.Event
	events, err := e.ReadAllWithUsers()
	if err != nil {
		return nil, err
	}
	targets := scoreTargets(events)
	people, err := fetchPeopleDay(stayWatchIDs(targets), weekday)
	if err != nil {
		return nil, err
	}
	members := make(map[int64]score.Member, len(people))
	for id, p := range people {
		members[id] = forecast.MemberTomorrow(p)
	}

	users := map[uint]model.User{}
	var cands []notify.Candidate
	for _, t := range targets {
		day, err := activityDay(t.eventIDs, weekday, t.options())
		if err != nil {
			log.Printf("notification: %s %d: %v", t.kind, t.id, err)
			continue
		}
		scores, presence := hourlyScores(t, day, members)
		c := notify.Candidate{Name: t.name, Scores: scores}
		for i, u := range t.interested {
			users[u.ID] = u
			c.Interested = append(c.Interested, notify.Member{ID: u.ID, Name: u.Name, Presence: presence[i]})
		}
		cands = append(cands, c)
	}

	picks := notify.Choose(cands, config.Notify.ScoreThreshold, score.LikelyThreshold)
	out := make([]Notification, 0, len(picks))
	for _, p := range picks {
		out = append(out, Notification{User: users[p.UserID], Message: notify.Line(dayLabel, p)})
	}
	return out, nil
}

// hourlyScores は 0〜23 時の各時間帯の成立スコアと、関心者ごと（t.interested の順）の在室確率
func hourlyScores(t scoreTarget, day forecast.ActivityDay, members map[int64]score.Member) ([]float64, [][]float64) {
	scores := make([]float64, forecast.Hours)
	presence := make([][]float64, len(t.interested))
	for i := range presence {
		presence[i] = make([]float64, forecast.Hours)
	}
	for h := range forecast.Hours {
		ps := make([]float64, len(t.interested))
		for i, u := range t.interested {
			if m, ok := members[u.StayWatchID]; ok {
				ps[i] = score.Presence(m, h, 0)
			}
			presence[i][h] = ps[i]
		}
		scores[h] = score.Score(ps, t.minNumber, day.Ongoing[h])
	}
	return scores, presence
}
