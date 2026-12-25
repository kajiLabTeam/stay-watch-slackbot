package service

import (
	"log"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/score"
	"github.com/kajiLabTeam/stay-watch-slackbot/board"
	"github.com/kajiLabTeam/stay-watch-slackbot/config"
	"github.com/kajiLabTeam/stay-watch-slackbot/forecast"
	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
)

// dayPredictionResponse は backend の GET /prediction/day の応答
type dayPredictionResponse struct {
	Result []struct {
		UserID       int64     `json:"userId"`
		Rate         float64   `json:"rate"`
		VisitCDF     []float64 `json:"visitCdf"`
		DepartureCDF []float64 `json:"departureCdf"`
	} `json:"result"`
}

// remainingVisitResponse は backend の GET /prediction/remaining/visit の応答
type remainingVisitResponse struct {
	Result []struct {
		UserID       int64    `json:"userId"`
		Arrived      bool     `json:"arrived"`
		InRoom       bool     `json:"inRoom"`
		LeftAt       *string  `json:"leftAt"`
		GraceMinutes float64  `json:"graceMinutes"`
		Probability  *float64 `json:"probability"`
	} `json:"result"`
}

// fetchPeopleDay は backend から、各ユーザの曜日 weekday の予測を取得する（キーは StayWatch ID）
func fetchPeopleDay(ids []int64, weekday time.Weekday) (map[int64]forecast.PersonToday, error) {
	out := make(map[int64]forecast.PersonToday, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var day dayPredictionResponse
	if err := stayWatchClient.Get(buildStayWatchURL(staywatch.Day, ids, toMySQLWeekday(weekday), ""), &day); err != nil {
		return nil, err
	}
	for _, d := range day.Result {
		out[d.UserID] = forecast.PersonToday{Rate: d.Rate, VisitCDF: d.VisitCDF, DepartureCDF: d.DepartureCDF}
	}
	return out, nil
}

// fetchPeopleToday は backend から、各ユーザの今日の予測と状況を取得する（キーは StayWatch ID）
func fetchPeopleToday(ids []int64, now time.Time) (map[int64]forecast.PersonToday, error) {
	out, err := fetchPeopleDay(ids, now.Weekday())
	if err != nil || len(ids) == 0 {
		return out, err
	}
	var rem remainingVisitResponse
	if err := stayWatchClient.Get(buildStayWatchURL(staywatch.Remaining, ids, -1, now.Format("15:04")), &rem); err != nil {
		return nil, err
	}
	for _, r := range rem.Result {
		p := out[r.UserID]
		p.Arrived, p.InRoom, p.Grace, p.Remaining = r.Arrived, r.InRoom, r.GraceMinutes, r.Probability
		if r.LeftAt != nil {
			if m, err := lib.TimeToMinutes(*r.LeftAt); err == nil {
				left := float64(m)
				p.LeftAt = &left
			}
		}
		out[r.UserID] = p
	}
	return out, nil
}

// scoreTarget は成立スコアを計算する対象（活動またはグループ）
type scoreTarget struct {
	kind       string
	id         uint
	name       string
	imageKey   *string
	minNumber  int
	eventIDs   []uint
	interested []model.User
}

// scoreTargets は活動とグループの一覧を作る。グループの関心者は、所属活動のどれかに関心を登録した人
func scoreTargets(events []model.Event) []scoreTarget {
	byID := make(map[uint]model.Event, len(events))
	var out []scoreTarget
	for _, ev := range events {
		byID[ev.ID] = ev
		out = append(out, scoreTarget{kind: "activity", id: ev.ID, name: ev.Name, imageKey: ev.ImageKey, minNumber: ev.MinNumber, eventIDs: []uint{ev.ID}, interested: eventUsers(ev)})
	}
	var g model.ActivityGroup
	groups, err := g.ReadAll()
	if err != nil {
		log.Printf("board scores: read activity groups: %v", err)
		return out
	}
	for _, grp := range groups {
		t := scoreTarget{kind: "group", id: grp.ID, name: grp.Name}
		seen := map[uint]bool{}
		for _, ge := range grp.Events {
			ev, ok := byID[ge.ID]
			if !ok {
				continue
			}
			t.eventIDs = append(t.eventIDs, ev.ID)
			// 最初に見つかった活動で初期化する（先頭の活動が一覧にないと、最低人数が 0 のままになるため）
			if len(t.eventIDs) == 1 || ev.MinNumber < t.minNumber {
				t.minNumber = ev.MinNumber
			}
			for _, u := range eventUsers(ev) {
				if !seen[u.ID] {
					seen[u.ID] = true
					t.interested = append(t.interested, u)
				}
			}
		}
		if len(t.eventIDs) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// options は予測の設定。個別の活動とグループで事前分布を変える
func (t scoreTarget) options() forecast.Options {
	if t.kind == "group" {
		return forecast.GroupOptions
	}
	return forecast.IndividualOptions
}

// stayWatchIDs は対象の関心者の StayWatch ID（重複なし）
func stayWatchIDs(targets []scoreTarget) []int64 {
	seen := map[int64]bool{}
	var ids []int64
	for _, t := range targets {
		for _, u := range t.interested {
			if u.StayWatchID > 0 && !seen[u.StayWatchID] {
				seen[u.StayWatchID] = true
				ids = append(ids, u.StayWatchID)
			}
		}
	}
	return ids
}

func eventUsers(ev model.Event) []model.User {
	users := make([]model.User, 0, len(ev.EventUsers))
	for _, eu := range ev.EventUsers {
		users = append(users, eu.User)
	}
	return users
}

// timeline は board・schedule のタイムラインの作り方
type timeline struct {
	hours   []int
	weekday time.Weekday
	// live なら今日の状況（在室中・一時退室中・まだ来ていない・もう来ない）で在室確率を補正する。
	// そうでなければ曜日の予測だけを使う
	live bool
	now  time.Time
	// ongoing なら「20 分以上続けて行われる確率」、そうでなければ「始まる確率」でスコアを出す
	ongoing bool
	topN    int
	floor   float64
}

// buildTimeline は各時間帯の、在室していそうな人と、成立スコアで選んだ活動・グループを返す。
// backend から予測を取れないときは、人と活動を空にして返す
func buildTimeline(v timeline) ([]BoardHour, error) {
	out := make([]BoardHour, len(v.hours))
	for i, h := range v.hours {
		out[i] = BoardHour{Hour: h, People: []BoardPerson{}, Activities: []BoardActivity{}}
	}
	if len(v.hours) == 0 {
		return out, nil
	}
	var e model.Event
	events, err := e.ReadAllWithUsers()
	if err != nil {
		return nil, err
	}
	var u model.User
	users, err := u.ReadAll()
	if err != nil {
		log.Printf("timeline: read users: %v", err)
		users = nil
	}
	targets := scoreTargets(events)

	ids := stayWatchIDs(targets)
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		seen[id] = true
	}
	for _, usr := range users {
		if usr.StayWatchID > 0 && !seen[usr.StayWatchID] {
			seen[usr.StayWatchID] = true
			ids = append(ids, usr.StayWatchID)
		}
	}
	var people map[int64]forecast.PersonToday
	if v.live {
		people, err = fetchPeopleToday(ids, v.now)
	} else {
		people, err = fetchPeopleDay(ids, v.weekday)
	}
	if err != nil {
		log.Printf("timeline: fetch predictions: %v", err)
		return out, nil
	}
	nowMin := float64(v.now.Hour()*60 + v.now.Minute())
	members := make(map[int64]score.Member, len(people))
	for id, p := range people {
		if v.live {
			members[id] = forecast.Member(p, nowMin, config.Board.Absent)
		} else {
			members[id] = forecast.MemberTomorrow(p)
		}
	}
	presence := func(stayWatchID int64, hour int) float64 {
		m, ok := members[stayWatchID]
		if !ok {
			return 0
		}
		return score.Presence(m, hour, nowMin)
	}
	likely := func(us []model.User, hour int) []BoardPerson {
		type cand struct {
			user model.User
			p    float64
		}
		cs := make([]cand, 0, len(us))
		for _, usr := range us {
			cs = append(cs, cand{usr, presence(usr.StayWatchID, hour)})
		}
		ps := []BoardPerson{}
		for _, c := range board.Likely(cs, func(c cand) float64 { return c.p }, score.LikelyThreshold) {
			ps = append(ps, newBoardPerson(c.user))
		}
		return ps
	}

	var withID []model.User
	for _, usr := range users {
		if usr.StayWatchID > 0 {
			withID = append(withID, usr)
		}
	}
	for i, h := range v.hours {
		out[i].People = likely(withID, h)
	}

	acts := make([][]BoardActivity, len(v.hours))
	for _, t := range targets {
		kind := board.KindNone
		if t.kind == "group" {
			if kind = board.KindOf(t.name); kind == board.KindNone {
				continue
			}
		}
		day, err := activityDay(t.eventIDs, v.weekday, t.options())
		if err != nil {
			log.Printf("timeline: %s %d: %v", t.kind, t.id, err)
			continue
		}
		q := day.Start
		if v.ongoing {
			q = day.Ongoing
		}
		for i, h := range v.hours {
			ps := make([]float64, len(t.interested))
			for j, usr := range t.interested {
				ps[j] = presence(usr.StayWatchID, h)
			}
			s := score.Score(ps, t.minNumber, q[h])
			if s <= 0 || s < v.floor {
				continue
			}
			if kind == board.KindNone {
				acts[i] = append(acts[i], BoardActivity{
					ID: t.id, Name: t.name, ImageURL: EventImageURL(t.imageKey), MinNumber: t.minNumber,
					Score: s, Members: likely(t.interested, h),
				})
				continue
			}
			g := &BoardGroup{ID: t.id, Name: t.name, MinNumber: t.minNumber, Score: s, Members: likely(t.interested, h)}
			field := &out[i].Play
			switch kind {
			case board.KindDigital:
				field = &out[i].Digital
			case board.KindAnalog:
				field = &out[i].Analog
			}
			if *field == nil || (*field).Score < s {
				*field = g
			}
		}
	}
	for i := range out {
		out[i].Activities = board.Top(acts[i], func(a BoardActivity) float64 { return a.Score }, v.topN, v.floor)
	}
	return out, nil
}

// GetScheduleData は PC・モバイルの画面用の、曜日 weekday（月〜金）の 0〜23 時の表示データを返す。
// 今日の曜日なら今日の状況を反映する
func GetScheduleData(weekday time.Weekday) (ScheduleData, error) {
	now := lib.NowJST()
	live := weekday == now.Weekday()
	hours := make([]int, 24)
	for h := range hours {
		hours[h] = h
	}
	tl, err := buildTimeline(timeline{
		hours:   hours,
		weekday: weekday,
		live:    live,
		now:     now,
		ongoing: true,
		topN:    config.Schedule.TopN,
		floor:   config.Schedule.ScoreFloor,
	})
	if err != nil {
		return ScheduleData{}, err
	}
	return ScheduleData{Weekday: toMySQLWeekday(weekday), Today: live, CurrentTime: now.Format("15:04"), Hours: tl}, nil
}
