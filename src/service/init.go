package service

import (
	"os"

	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/slack-go/slack"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// StayWatch はStayWatch APIの設定を保持する
type StayWatch struct {
	BaseURL     string
	Users       string
	Presence    string
	Probability string
	Time        string
	OpenDays    string
	Day         string
	Remaining   string
	APIKey      string
}

// StaywatchUsers はStayWatchシステムのユーザーを表す
type StaywatchUsers struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// StayWatchTag はStayWatchユーザーに付与されるタグを表す
type StayWatchTag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// StayWatchUserDetail はStayWatchのユーザー詳細（タグ情報を含む）を表す
type StayWatchUserDetail struct {
	ID   int64          `json:"id"`
	Name string         `json:"name"`
	Tags []StayWatchTag `json:"tags"`
}

// Probability はユーザーの来訪確率を表す
type Probability struct {
	UserID      int     `json:"userId"`
	UserName    string  `json:"userName"`
	Probability float64 `json:"probability"`
}

// Result はStayWatch APIからの予測結果を表す
type Result struct {
	UserID         int64   `json:"userId"`
	Probability    float64 `json:"probability"`
	PredictionTime string  `json:"predictionTime"`
}

// StayWatchResponse はStayWatch APIからのレスポンスを表す
type StayWatchResponse struct {
	Weekday   int      `json:"weekday"`
	Time      string   `json:"time"`
	IsForward bool     `json:"isForward"`
	Result    []Result `json:"result"`
}

// Prediction はユーザーの予測来訪・退室時刻を表す
type Prediction struct {
	UserID    int64
	Visit     string
	Departure string
}

var (
	staywatch       StayWatch
	stayWatchClient *lib.StayWatchClient
	slackClient     *slack.Client
	// slackBotToken は url_private など Slack API 以外のエンドポイントに
	// 直接 Bearer 認証をかける場合に使う
	slackBotToken string
)

func init() {
	staywatch.BaseURL = getEnv("STAYWATCH_URL", "")
	staywatch.Users = getEnv("STAYWATCH_USERS_PATH", "")
	staywatch.Presence = getEnv("STAYWATCH_PRESENCE_PATH", "/stayers")
	staywatch.Probability = getEnv("STAYWATCH_PROBABILITY_PATH", "")
	staywatch.Time = getEnv("STAYWATCH_TIME_PATH", "")
	staywatch.OpenDays = getEnv("STAYWATCH_OPEN_DAYS_PATH", "/open-days")
	staywatch.Day = getEnv("STAYWATCH_DAY_PATH", "/prediction/day")
	staywatch.Remaining = getEnv("STAYWATCH_REMAINING_PATH", "/prediction/remaining/visit")
	staywatch.APIKey = getEnv("STAYWATCH_API_KEY", "")

	stayWatchClient = lib.NewStayWatchClient(staywatch.APIKey)
	slackBotToken = getEnv("SLACK_BOT_USER_OAUTH_TOKEN", "")
	slackClient = slack.New(slackBotToken)
}
