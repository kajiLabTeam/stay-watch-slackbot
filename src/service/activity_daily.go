package service

import (
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/days"
	"github.com/kajiLabTeam/stay-watch-predict/session"
	"github.com/kajiLabTeam/stay-watch-slackbot/forecast"
	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
)

// openDaysLookback は開室日を backend から取得する期間（日）。backend の上限（約 3 年）に収める
const openDaysLookback = 1000

// openDaysResponse は backend の GET /open-days の応答
type openDaysResponse struct {
	From     string   `json:"from"`
	To       string   `json:"to"`
	OpenDays []string `json:"openDays"`
}

var openDaysCache struct {
	sync.Mutex
	day  time.Time
	from time.Time
	set  days.Set
}

// openDaysFunc は開室日の判定を返す。backend の一覧を 1 日 1 回取得して使い回す。
// 取得できなかったとき、または一覧の期間より前の日は、開室日とみなす
func openDaysFunc(today time.Time) forecast.OpenDays {
	today = days.Of(today)
	openDaysCache.Lock()
	defer openDaysCache.Unlock()
	if !openDaysCache.day.Equal(today) {
		from := today.AddDate(0, 0, -openDaysLookback)
		set, err := fetchOpenDays(from, today.AddDate(0, 0, -1))
		if err != nil {
			log.Printf("open days: %v; treating every day as open", err)
			return nil
		}
		openDaysCache.day, openDaysCache.from, openDaysCache.set = today, from, set
	}
	from, set := openDaysCache.from, openDaysCache.set
	return func(d time.Time) bool { return d.Before(from) || set.Has(d) }
}

func fetchOpenDays(from, to time.Time) (days.Set, error) {
	if staywatch.BaseURL == "" {
		return nil, fmt.Errorf("STAYWATCH_URL is not set")
	}
	u, err := url.Parse(staywatch.BaseURL + staywatch.OpenDays)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("from", from.Format(time.DateOnly))
	q.Set("to", to.Format(time.DateOnly))
	u.RawQuery = q.Encode()
	var res openDaysResponse
	if err := stayWatchClient.Get(u.String(), &res); err != nil {
		return nil, err
	}
	set := days.Set{}
	for _, s := range res.OpenDays {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			return nil, fmt.Errorf("open day %q: %w", s, err)
		}
		set.Add(d)
	}
	return set, nil
}

// sessionLogs は活動ログを stay-watch-predict の形に変える
func sessionLogs(logs []model.Log) []session.Log {
	out := make([]session.Log, 0, len(logs))
	for _, l := range logs {
		var st session.Status
		switch l.Status.Name {
		case "start":
			st = session.Start
		case "end":
			st = session.End
		default:
			st = session.Pose
		}
		out = append(out, session.Log{Time: l.EventTime.In(lib.JST), Status: st})
	}
	return out
}

// activityDay は活動（グループなら所属する活動）の、曜日 weekday の確率を計算する。
// opt は、個別の活動なら forecast.IndividualOptions、グループなら forecast.GroupOptions
func activityDay(eventIDs []uint, weekday time.Weekday, opt forecast.Options) (forecast.ActivityDay, error) {
	today := lib.NowJST()
	var logs [][]session.Log
	for _, id := range eventIDs {
		l := model.Log{EventID: id}
		ls, err := l.ReadByEventID()
		if err != nil {
			return forecast.ActivityDay{}, err
		}
		logs = append(logs, sessionLogs(ls))
	}
	return forecast.Activity(logs, openDaysFunc(today), today, weekday, opt), nil
}

// GetAllActivityProbabilitiesWithDaily は GetAllActivityProbabilities の結果に、
// 日単位の確率（起こる確率・始まる確率・終わる確率・行っている確率）を加えて返す
func GetAllActivityProbabilitiesWithDaily(weekday time.Weekday) ([]ActivityProbability, error) {
	results, err := GetAllActivityProbabilities(weekday)
	if err != nil {
		return nil, err
	}
	for i := range results {
		day, err := activityDay([]uint{results[i].EventID}, weekday, forecast.IndividualOptions)
		if err != nil {
			return nil, err
		}
		results[i].Occurrence = &day.Occurrence
		results[i].StartProbabilities = day.Start
		results[i].EndProbabilities = day.End
		results[i].OngoingProbabilities = day.Ongoing
	}
	return results, nil
}

// ActivityGroupProbability はグループの、ある曜日の確率
type ActivityGroupProbability struct {
	GroupID              uint      `json:"group_id"`
	GroupName            string    `json:"group_name"`
	Occurrence           float64   `json:"occurrence"`
	StartProbabilities   []float64 `json:"start_probabilities"`
	EndProbabilities     []float64 `json:"end_probabilities"`
	OngoingProbabilities []float64 `json:"ongoing_probabilities"`
}

// GetActivityGroupProbability はグループ id の曜日 weekday の確率を返す。
// グループの 1 日は、所属する活動のセッションをすべて合わせたものとして数える
func GetActivityGroupProbability(id uint, weekday time.Weekday) (ActivityGroupProbability, error) {
	g := model.ActivityGroup{}
	g.ID = id
	if err := g.ReadByID(); err != nil {
		return ActivityGroupProbability{}, err
	}
	ids := make([]uint, len(g.Events))
	for i, e := range g.Events {
		ids[i] = e.ID
	}
	day, err := activityDay(ids, weekday, forecast.GroupOptions)
	if err != nil {
		return ActivityGroupProbability{}, err
	}
	return ActivityGroupProbability{
		GroupID:              g.ID,
		GroupName:            g.Name,
		Occurrence:           day.Occurrence,
		StartProbabilities:   day.Start,
		EndProbabilities:     day.End,
		OngoingProbabilities: day.Ongoing,
	}, nil
}
