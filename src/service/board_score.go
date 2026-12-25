package service

import (
	"log"
	"sort"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/score"
	"github.com/kajiLabTeam/stay-watch-slackbot/config"
	"github.com/kajiLabTeam/stay-watch-slackbot/forecast"
	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
)

// BoardScore はある時間帯の、活動（またはグループ）の成立スコア
type BoardScore struct {
	// "activity" または "group"
	Type string `json:"type" example:"activity"`
	// イベント ID またはグループ ID
	ID   uint   `json:"id" example:"5"`
	Name string `json:"name" example:"カタン"`
	// 成立に必要な最低人数（グループは所属活動の最小）
	MinNumber int `json:"minNumber" example:"3"`
	// 成立スコア = P(関心者の在室人数 ≥ 最低人数) × その時間帯に行っている確率
	Score float64 `json:"score" example:"0.42"`
	// 参加しそうな人：その時間帯の在室確率が 0.5 以上の関心者
	LikelyMembers []BoardPerson `json:"likelyMembers"`
}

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
		out = append(out, scoreTarget{kind: "activity", id: ev.ID, name: ev.Name, minNumber: ev.MinNumber, eventIDs: []uint{ev.ID}, interested: eventUsers(ev)})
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

// attachBoardScores は hours の各列に成立スコアを付ける。backend から予測を取れないときは空のままにする
func attachBoardScores(hours []BoardHour, events []model.Event, now time.Time) {
	if len(hours) == 0 {
		return
	}
	targets := scoreTargets(events)
	people, err := fetchPeopleToday(stayWatchIDs(targets), now)
	if err != nil {
		log.Printf("board scores: fetch predictions: %v", err)
		return
	}
	nowMin := float64(now.Hour()*60 + now.Minute())
	members := make(map[int64]score.Member, len(people))
	for id, p := range people {
		members[id] = forecast.Member(p, nowMin, config.Board.Absent)
	}

	for _, t := range targets {
		day, err := activityDay(t.eventIDs, now.Weekday(), t.options())
		if err != nil {
			log.Printf("board scores: %s %d: %v", t.kind, t.id, err)
			continue
		}
		for i := range hours {
			h := hours[i].Hour
			ps := make([]float64, 0, len(t.interested))
			likely := []BoardPerson{}
			for _, u := range t.interested {
				m, ok := members[u.StayWatchID]
				if !ok {
					ps = append(ps, 0)
					continue
				}
				p := score.Presence(m, h, nowMin)
				ps = append(ps, p)
				if p >= score.LikelyThreshold {
					likely = append(likely, newBoardPerson(u))
				}
			}
			s := score.Score(ps, t.minNumber, day.Ongoing[h])
			if s <= 0 || s < config.Board.ScoreDisplay {
				continue
			}
			hours[i].Scores = append(hours[i].Scores, BoardScore{
				Type: t.kind, ID: t.id, Name: t.name, MinNumber: t.minNumber, Score: s, LikelyMembers: likely,
			})
		}
	}
	for i := range hours {
		sort.SliceStable(hours[i].Scores, func(a, b int) bool { return hours[i].Scores[a].Score > hours[i].Scores[b].Score })
	}
}
