package service

import (
	"log"

	"github.com/kajiLabTeam/stay-watch-slackbot/config"
	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
)

// board（ダッシュボード）と schedule（PC・モバイル）の応答。moment-board の src/types.ts を契約とする

const (
	// boardHourStart はダッシュボードのタイムラインの最も早い時刻（この時刻より前は 11 時始まりに丸める）
	boardHourStart = 11
	// boardHourEnd はダッシュボードのタイムラインに出す最も遅い時刻。これを超える列は出さない
	boardHourEnd = 19
	// boardHourCount はダッシュボードのタイムラインに並べる列数
	boardHourCount = 4
)

// BoardPerson は人 1 人（参加できそうな人、在室していそうな人）
type BoardPerson struct {
	// ユーザー名
	Name string `json:"name" example:"山田太郎"`
	// アイコン画像URL
	AvatarURL string `json:"avatarUrl" example:"https://example.com/avatar.png"`
}

// BoardActivity は個別の活動 1 件
type BoardActivity struct {
	// イベントID
	ID uint `json:"id" example:"5"`
	// 活動（イベント）名
	Name string `json:"name" example:"カタン"`
	// 活動の画像URL。未登録の場合は null
	ImageURL *string `json:"imageUrl" example:"https://example.com/daycast/events/5.png" extensions:"x-nullable=true"`
	// 活動の成立に必要な最低人数
	MinNumber int `json:"minNumber" example:"3"`
	// 成立スコア（0〜1）。board は P(関心者の在室人数 ≥ 最低人数) × その時間帯に始まる確率、
	// schedule は P(関心者の在室人数 ≥ 最低人数) × その時間帯に 20 分以上続けて行われる確率
	Score float64 `json:"score" example:"0.42"`
	// 参加できそうな人：関心を登録していて、その時間帯の在室確率が 0.5 以上の人（在室確率の高い順）
	Members []BoardPerson `json:"members"`
}

// BoardGroup はグループ（遊び全体・デジタル・アナログ）1 件。項目の意味は BoardActivity と同じ
type BoardGroup struct {
	// グループID
	ID uint `json:"id" example:"1"`
	// グループ名
	Name string `json:"name" example:"遊び"`
	// 成立に必要な最低人数（所属する活動の最小）
	MinNumber int `json:"minNumber" example:"2"`
	// 成立スコア（0〜1）
	Score float64 `json:"score" example:"0.61"`
	// 参加できそうな人：所属するどれかの活動に関心を登録していて、その時間帯の在室確率が 0.5 以上の人
	Members []BoardPerson `json:"members"`
}

// BoardHour は 1 時間ぶんの表示データ
type BoardHour struct {
	// 時（JST、0〜23）
	Hour int `json:"hour" example:"15"`
	// その時間帯に在室していそうな人（在室確率 0.5 以上、高い順）
	People []BoardPerson `json:"people"`
	// 個別の活動。成立スコアの高い順に上位 N 件（下限未満は出さない）
	Activities []BoardActivity `json:"activities"`
	// 遊び全体（グループ「遊び」）。下限未満なら null
	Play *BoardGroup `json:"play" extensions:"x-nullable=true"`
	// デジタルゲーム（グループ「Switch」）。下限未満なら null
	Digital *BoardGroup `json:"digital" extensions:"x-nullable=true"`
	// アナログゲーム（グループ「ボドゲ」）。下限未満なら null
	Analog *BoardGroup `json:"analog" extensions:"x-nullable=true"`
}

// BoardPresentMember は現在在室している人を表す
type BoardPresentMember struct {
	// ユーザー名
	Name string `json:"name" example:"山田太郎"`
	// アイコン画像URL
	AvatarURL string `json:"avatarUrl" example:"https://example.com/avatar.png"`
}

// BoardPresence は在室情報を表す（StayWatchの在室者に、DBのアイコンURLを補って返す）
type BoardPresence struct {
	// 現在在室中のメンバーの配列（取得失敗時は空配列）
	Members []BoardPresentMember `json:"members"`
}

// BoardData はダッシュボード（GET /api/board）の表示データ
type BoardData struct {
	// データ生成時点の現在時刻（JST、"HH:MM"形式）
	CurrentTime string `json:"currentTime" example:"15:04"`
	// 在室情報
	Presence BoardPresence `json:"presence"`
	// 現在時刻から最大 4 時間ぶん（11〜19 時）のタイムライン。活動はその時間帯に始まりそうなもの
	Hours []BoardHour `json:"hours"`
}

// ScheduleData は PC・モバイルの画面（GET /api/schedule）の表示データ
type ScheduleData struct {
	// 曜日（0 = 月曜 … 4 = 金曜）
	Weekday int `json:"weekday" example:"0"`
	// 今日の曜日なら true。そのときは今日の状況（在室中・一時退室中・もう来ない）を反映する
	Today bool `json:"today" example:"true"`
	// データ生成時点の現在時刻（JST、"HH:MM"形式）
	CurrentTime string `json:"currentTime" example:"15:04"`
	// 0〜23 時のタイムライン。活動はその時間帯に行われていそうなもの
	Hours []BoardHour `json:"hours"`
}

// GetBoardData はダッシュボード用の表示データを返す
func GetBoardData() (BoardData, error) {
	now := lib.NowJST()
	hours, err := buildTimeline(timeline{
		hours:   boardHourRange(now.Hour()),
		weekday: now.Weekday(),
		live:    true,
		now:     now,
		ongoing: false,
		topN:    config.Board.TopN,
		floor:   config.Board.ScoreFloor,
	})
	if err != nil {
		return BoardData{}, err
	}
	return BoardData{
		CurrentTime: now.Format("15:04"),
		Presence:    BoardPresence{Members: buildBoardPresence()},
		Hours:       hours,
	}, nil
}

// buildBoardPresence は StayWatch の現在の在室者を取得し、DBのアイコンURLを補って返す。
// 取得に失敗しても board 全体は返せるよう、失敗時は空配列にする
func buildBoardPresence() []BoardPresentMember {
	members := []BoardPresentMember{}

	stayers, err := GetStayWatchPresence()
	if err != nil {
		log.Printf("failed to fetch presence from StayWatch: %v", err)
		return members
	}

	var u model.User
	users, err := u.ReadAll()
	if err != nil {
		log.Printf("failed to read users for presence: %v", err)
		users = nil
	}
	userByStayWatchID := make(map[int64]model.User, len(users))
	for _, user := range users {
		userByStayWatchID[user.StayWatchID] = user
	}

	for _, s := range stayers {
		member := BoardPresentMember{Name: s.Name}
		if user, ok := userByStayWatchID[s.ID]; ok {
			member.Name = user.Name
			member.AvatarURL = user.IconURL
		}
		members = append(members, member)
	}
	return members
}

// boardHourRange はダッシュボードに出す時刻の列を返す。
// 現在時刻を先頭に boardHourCount 時間ぶん並べる。boardHourStart より前は boardHourStart 始まりに、
// boardHourEnd を超える列は出さない（夜間は列が減っていき、最終的に空になる）
func boardHourRange(nowHour int) []int {
	start := nowHour
	if start < boardHourStart {
		start = boardHourStart
	}

	hours := make([]int, 0, boardHourCount)
	for hour := start; hour < start+boardHourCount && hour <= boardHourEnd; hour++ {
		hours = append(hours, hour)
	}
	return hours
}

// newBoardPerson は表示用の人物データを作る
func newBoardPerson(user model.User) BoardPerson {
	return BoardPerson{
		Name:      user.Name,
		AvatarURL: user.IconURL,
	}
}
