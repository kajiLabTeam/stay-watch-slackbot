package service

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/score"
	"github.com/kajiLabTeam/stay-watch-slackbot/board"
	"github.com/kajiLabTeam/stay-watch-slackbot/config"
	"github.com/kajiLabTeam/stay-watch-slackbot/forecast"
	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
)

// ダッシュボード（GET /api/board）。moment-board の src/types.ts を契約とする。
//
//   - 列は今の時刻から最大 4 時間ぶん（11〜19 時）。
//   - 帯：各列の遊び全体（グループ「遊び」）の実施中の確率を、config.Board.PlayLevels で段にする。
//   - おすすめの活動：個別の活動の実施中の確率の上位 config.Board.TopN 件（下限 config.Board.IconFloor）。
//   - 参加できそうな人：遊びのどれかの活動に関心を登録していて、その時間帯の在室確率が 0.5 以上の人。
//   - 今の列：今日の活動ログから、今行われている活動と参加者（途中で加わった人も）。
//   - 通知：RunBoardNoticeLoop が毎分判定して model.BoardNotice に記録し、「あり」で出した通知を
//     config.Board.NoticeShow の間、応答の notice に入れる。

// BoardIcon はおすすめの活動 1 件
type BoardIcon struct {
	// イベントID
	ID uint `json:"id" example:"5"`
	// 活動名
	Name string `json:"name" example:"スマブラ"`
	// 活動の画像URL。未登録の場合は null
	ImageURL *string `json:"imageUrl" extensions:"x-nullable=true"`
}

// BoardOngoing は今行われている活動 1 件（実績）
type BoardOngoing struct {
	// イベントID
	ID uint `json:"id" example:"5"`
	// 活動名
	Name string `json:"name" example:"スマブラ"`
	// 活動の画像URL。未登録の場合は null
	ImageURL *string `json:"imageUrl" extensions:"x-nullable=true"`
	// 始まった時刻（JST、"HH:MM"）
	StartedAt string `json:"startedAt" example:"14:10"`
	// 参加者（途中で加わった人も）
	Members []BoardPerson `json:"members"`
}

// BoardColumn は 1 時間ぶんの列
type BoardColumn struct {
	// 時（JST、0〜23）
	Hour int `json:"hour" example:"15"`
	// 今の時間帯の列なら true
	IsNow bool `json:"isNow" example:"true"`
	// 帯の段（0〜3）。遊びの実施中の確率を 0.10・0.20・0.30 で区切る
	PlayLevel int `json:"playLevel" example:"2"`
	// おすすめの活動（最大 3 件、確率の高い順）
	Recommended []BoardIcon `json:"recommended"`
	// 参加できそうな人（在室確率の高い順）
	Members []BoardPerson `json:"members"`
	// 今行われている活動。今の列だけで、ほかの列は空
	Ongoing []BoardOngoing `json:"ongoing"`
}

// BoardNotice は通知 1 件。ID が変わったら画面は通知（動画）を出す
type BoardNotice struct {
	// 通知の ID（日付と時間帯。例 "2027-01-05T16"）
	ID string `json:"id" example:"2027-01-05T16"`
	// 遊べそうな時間帯（時、JST）
	Hour int `json:"hour" example:"16"`
	// おすすめの活動
	Activities []BoardIcon `json:"activities"`
	// 参加できそうな人
	Members []BoardPerson `json:"members"`
}

// BoardData はダッシュボード（GET /api/board）の表示データ
type BoardData struct {
	// データ生成時点の現在時刻（JST、"HH:MM"形式）
	CurrentTime string `json:"currentTime" example:"15:04"`
	// 今の時刻から最大 4 時間ぶん（11〜19 時）の列。夜間は空配列
	Hours []BoardColumn `json:"hours"`
	// 通知。出していないときは null
	Notice *BoardNotice `json:"notice" extensions:"x-nullable=true"`
}

// dayCache は活動の曜日の確率を日ごとに使い回す（今日のログは使わないので、日が変わるまで同じ）
var dayCache struct {
	sync.Mutex
	date string
	m    map[string]forecast.ActivityDay
}

func cachedActivityDay(ids []uint, weekday time.Weekday, now time.Time) (forecast.ActivityDay, error) {
	date := now.Format(time.DateOnly)
	key := fmt.Sprint(int(weekday), ids)
	dayCache.Lock()
	defer dayCache.Unlock()
	if dayCache.date != date {
		dayCache.date, dayCache.m = date, map[string]forecast.ActivityDay{}
	}
	if d, ok := dayCache.m[key]; ok {
		return d, nil
	}
	d, err := activityDay(ids, weekday, forecast.DefaultOptions)
	if err != nil {
		return d, err
	}
	dayCache.m[key] = d
	return d, nil
}

// boardLive は今日の、ダッシュボードの計算に使うもの
type boardLive struct {
	now    time.Time
	nowMin float64
	events []model.Event
	// play はグループ「遊び」。なければ nil
	play     *scoreTarget
	playDay  forecast.ActivityDay
	members  map[int64]score.Member
	sessions []board.Session
	users    map[uint]model.User
}

// todaySessions は今日の活動ログからセッションを作る。users は参加者のユーザ
func todaySessions(now time.Time) ([]board.Session, map[uint]model.User, error) {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, lib.JST)
	logs, err := model.ReadLogsBetween(start, now.Add(time.Minute))
	if err != nil {
		return nil, nil, err
	}
	users := map[uint]model.User{}
	in := make([]board.Log, 0, len(logs))
	for _, l := range logs {
		t := l.EventTime.In(lib.JST)
		bl := board.Log{EventID: l.EventID, Minute: float64(t.Hour()*60 + t.Minute()), Status: l.Status.Name}
		for _, u := range l.ParticipateUsers {
			users[u.ID] = u
			bl.Participants = append(bl.Participants, u.ID)
		}
		in = append(in, bl)
	}
	nowMin := float64(now.Hour()*60 + now.Minute())
	return board.Sessions(in, nowMin), users, nil
}

// playTarget はグループ「遊び」の対象（所属する活動と関心者）。なければ nil
func playTarget(events []model.Event) *scoreTarget {
	for _, t := range scoreTargets(events) {
		if t.kind == "group" && board.KindOf(t.name) == board.KindPlay {
			t := t
			return &t
		}
	}
	return nil
}

func newBoardLive(now time.Time, withPeople bool) (*boardLive, error) {
	var e model.Event
	events, err := e.ReadAllWithUsers()
	if err != nil {
		return nil, err
	}
	b := &boardLive{now: now, nowMin: float64(now.Hour()*60 + now.Minute()), events: events, members: map[int64]score.Member{}}
	b.play = playTarget(events)
	if b.play != nil {
		if b.playDay, err = cachedActivityDay(b.play.eventIDs, now.Weekday(), now); err != nil {
			return nil, err
		}
	}
	if b.sessions, b.users, err = todaySessions(now); err != nil {
		return nil, err
	}
	if withPeople && b.play != nil {
		people, err := fetchPeopleToday(stayWatchIDs([]scoreTarget{*b.play}), now)
		if err != nil {
			// backend から予測を取れなくても、帯・おすすめの活動・今の活動は出す
			log.Printf("board: fetch predictions: %v", err)
		}
		for id, p := range people {
			b.members[id] = forecast.Member(p, b.nowMin, config.Board.Absent)
		}
	}
	return b, nil
}

// playOngoing はその時間帯の遊びの実施中の確率
func (b *boardLive) playOngoing(h int) float64 {
	if b.play == nil || h < 0 || h >= len(b.playDay.Ongoing) {
		return 0
	}
	return b.playDay.Ongoing[h]
}

// playSessions は今日の、遊びに属する活動のセッション
func (b *boardLive) playSessions() []board.Session {
	if b.play == nil {
		return nil
	}
	in := map[uint]bool{}
	for _, id := range b.play.eventIDs {
		in[id] = true
	}
	var out []board.Session
	for _, s := range b.sessions {
		if in[s.EventID] {
			out = append(out, s)
		}
	}
	return out
}

// recommended はその時間帯のおすすめの活動（個別の活動の実施中の確率の上位）
func (b *boardLive) recommended(h int) []BoardIcon {
	type cand struct {
		icon BoardIcon
		p    float64
	}
	var cs []cand
	for _, ev := range b.events {
		d, err := cachedActivityDay([]uint{ev.ID}, b.now.Weekday(), b.now)
		if err != nil {
			log.Printf("board: activity %d: %v", ev.ID, err)
			continue
		}
		if h < len(d.Ongoing) {
			cs = append(cs, cand{BoardIcon{ID: ev.ID, Name: ev.Name, ImageURL: EventImageURL(ev.ImageKey)}, d.Ongoing[h]})
		}
	}
	out := []BoardIcon{}
	for _, c := range board.Top(cs, func(c cand) float64 { return c.p }, config.Board.TopN, config.Board.IconFloor) {
		out = append(out, c.icon)
	}
	return out
}

// likelyPlayers はその時間帯に遊びに参加できそうな人
func (b *boardLive) likelyPlayers(h int) []BoardPerson {
	out := []BoardPerson{}
	if b.play == nil {
		return out
	}
	type cand struct {
		user model.User
		p    float64
	}
	cs := make([]cand, 0, len(b.play.interested))
	for _, u := range b.play.interested {
		if m, ok := b.members[u.StayWatchID]; ok {
			cs = append(cs, cand{u, score.Presence(m, h, b.nowMin)})
		}
	}
	for _, c := range board.Likely(cs, func(c cand) float64 { return c.p }, score.LikelyThreshold) {
		out = append(out, newBoardPerson(c.user))
	}
	return out
}

// ongoing は今行われている活動（実績）
func (b *boardLive) ongoing() []BoardOngoing {
	byID := make(map[uint]model.Event, len(b.events))
	for _, ev := range b.events {
		byID[ev.ID] = ev
	}
	out := []BoardOngoing{}
	for _, s := range board.Ongoing(b.sessions) {
		ev, ok := byID[s.EventID]
		if !ok {
			continue
		}
		o := BoardOngoing{ID: ev.ID, Name: ev.Name, ImageURL: EventImageURL(ev.ImageKey), StartedAt: board.Clock(s.Start), Members: []BoardPerson{}}
		for _, id := range s.Participants {
			if u, ok := b.users[id]; ok {
				o.Members = append(o.Members, newBoardPerson(u))
			}
		}
		out = append(out, o)
	}
	return out
}

// GetBoardData はダッシュボード用の表示データを返す
func GetBoardData() (BoardData, error) {
	now := lib.NowJST()
	b, err := newBoardLive(now, true)
	if err != nil {
		return BoardData{}, err
	}
	data := BoardData{CurrentTime: now.Format("15:04"), Hours: []BoardColumn{}}
	for _, h := range boardHourRange(now.Hour()) {
		col := BoardColumn{
			Hour:        h,
			IsNow:       h == now.Hour(),
			PlayLevel:   board.PlayLevel(b.playOngoing(h), config.Board.PlayLevels),
			Recommended: b.recommended(h),
			Members:     b.likelyPlayers(h),
			Ongoing:     []BoardOngoing{},
		}
		if col.IsNow {
			col.Ongoing = b.ongoing()
		}
		data.Hours = append(data.Hours, col)
	}
	rec, err := model.ReadBoardNoticeByDate(now.Format(time.DateOnly))
	if err != nil {
		log.Printf("board: read notice: %v", err)
	}
	if rec != nil && rec.Fired && now.Sub(rec.CreatedAt) < config.Board.NoticeShow {
		data.Notice = &BoardNotice{
			ID:         board.NoticeID(now, rec.Hour),
			Hour:       rec.Hour,
			Activities: b.recommended(rec.Hour),
			Members:    b.likelyPlayers(rec.Hour),
		}
	}
	return data, nil
}

// boardNoticeConfig は通知を出す条件
func boardNoticeConfig() board.NoticeConfig {
	return board.NoticeConfig{
		Threshold:     config.Board.NoticeThreshold,
		WindowMinutes: int(config.Board.NoticeWindow / time.Minute),
		FirstHour:     boardHourStart,
		LastHour:      boardHourEnd,
	}
}

// EvaluateBoardNotice は時刻 now に通知を出すかどうかを判定し、出すなら記録する。
// 通知「なし」のときも、出すはずだったことを Fired = false で記録する（1 日 1 件まで）
func EvaluateBoardNotice(now time.Time) error {
	cfg := boardNoticeConfig()
	x := board.NoticeCheck{Hour: now.Hour(), Minute: now.Minute(), Play: 1}
	if !cfg.Due(x) {
		return nil // 時間帯の外（重い計算をしない）
	}
	date := now.Format(time.DateOnly)
	existing, err := model.ReadBoardNoticeByDate(date)
	if err != nil {
		return err
	}
	if existing != nil {
		return nil
	}
	b, err := newBoardLive(now, false)
	if err != nil {
		return err
	}
	played := b.playSessions()
	x.Play = b.playOngoing(now.Hour())
	x.PlayedBefore = board.PlayedIn(played, now.Hour()-1)
	x.PlayingNow = len(board.Ongoing(played)) > 0
	if !cfg.Due(x) {
		return nil
	}
	enabled, _, err := boardNotifyEnabled()
	if err != nil {
		return err
	}
	rec := &model.BoardNotice{Date: date, Hour: now.Hour(), Fired: enabled, PlayProbability: x.Play}
	if err := model.CreateBoardNotice(rec); err != nil {
		// 同じ日の記録が同時に作られた（一意制約）ときは、先に作られたほうを使う
		if again, _ := model.ReadBoardNoticeByDate(date); again != nil {
			return nil
		}
		return err
	}
	log.Printf("board notice: %s %d時 play=%.3f fired=%v", date, rec.Hour, rec.PlayProbability, rec.Fired)
	return nil
}

// RunBoardNoticeLoop は毎分、通知を判定する。main から goroutine で呼ぶ
func RunBoardNoticeLoop() {
	tick := func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("board notice: panic: %v", r)
			}
		}()
		if err := EvaluateBoardNotice(lib.NowJST()); err != nil {
			log.Printf("board notice: %v", err)
		}
	}
	tick()
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for range t.C {
		tick()
	}
}

// BoardNotifyState は通知のあり・なし
type BoardNotifyState struct {
	// 通知を出すなら true
	Enabled bool `json:"enabled" example:"true"`
	// その状態になった時刻。一度も切り替えていなければ null（なし）
	Since *time.Time `json:"since" extensions:"x-nullable=true"`
}

// boardNotifyEnabled は今の通知のあり・なしと、その状態になった時刻。一度も切り替えていなければ「なし」
func boardNotifyEnabled() (bool, *time.Time, error) {
	s, err := model.ReadLatestBoardNotifySwitch()
	if err != nil || s == nil {
		return false, nil, err
	}
	return s.Enabled, &s.CreatedAt, nil
}

// GetBoardNotifyState は今の通知のあり・なしを返す
func GetBoardNotifyState() (BoardNotifyState, error) {
	enabled, since, err := boardNotifyEnabled()
	return BoardNotifyState{Enabled: enabled, Since: since}, err
}

// SetBoardNotify は通知のあり・なしを切り替え、履歴に残す
func SetBoardNotify(enabled bool) (BoardNotifyState, error) {
	s, err := model.CreateBoardNotifySwitch(enabled)
	if err != nil {
		return BoardNotifyState{}, err
	}
	return BoardNotifyState{Enabled: s.Enabled, Since: &s.CreatedAt}, nil
}

// BoardNotifyLog は通知の記録（分析用）
type BoardNotifyLog struct {
	// あり・なしの切り替え（古い順）
	Switches []model.BoardNotifySwitch `json:"switches"`
	// 通知の判定（日付順）。fired = false は「なし」の期間で、出すはずだったもの
	Notices []model.BoardNotice `json:"notices"`
}

// GetBoardNotifyLog は通知の記録を返す
func GetBoardNotifyLog() (BoardNotifyLog, error) {
	sw, err := model.ReadBoardNotifySwitches()
	if err != nil {
		return BoardNotifyLog{}, err
	}
	ns, err := model.ReadBoardNotices()
	if err != nil {
		return BoardNotifyLog{}, err
	}
	return BoardNotifyLog{Switches: sw, Notices: ns}, nil
}
