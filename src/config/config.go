// Package config は環境変数から読み込むアプリケーション設定を集約する。
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return defaultValue
	}
	return f
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	i, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return i
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return defaultValue
	}
	return d
}

func getEnvStringSlice(key string, defaultValue []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return defaultValue
	}
	return result
}

// CORSConfig はCORSミドルウェアの設定を保持する
type CORSConfig struct {
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	AllowCredentials bool
	MaxAge           time.Duration
}

// ServerConfig はHTTPサーバーの設定を保持する
type ServerConfig struct {
	Port           string
	TrustedProxies []string
}

// BoardThresholds は board API（ダッシュボード）の設定
type BoardThresholds struct {
	// TopN は時間帯ごとに出す個別の活動の数（既定 3）
	TopN int
	// ScoreFloor は出す成立スコアの下限。仮の値（既定 0.05）で、検証で決める
	ScoreFloor float64
	// Absent はまだ来ていない人を「もう来ない」とみなす、これから来る確率の上限 θ_不在（board・schedule 共通）。
	// 既定 0.2：評価実験（2026-10〜12）で、判定後に実際に来た割合（誤判定率）が 4.5% と 5% 以下に収まる最大の候補
	// （候補 0.05・0.1・0.2）。来なかった場面の 86% を判定できる
	Absent float64
}

// ScheduleConfig は schedule API（PC・モバイル）の設定。項目の意味は BoardThresholds と同じ
type ScheduleConfig struct {
	TopN       int
	ScoreFloor float64
}

// NotifyConfig は通知（GET /notification）の設定
type NotifyConfig struct {
	// ScoreThreshold は通知する成立スコアの下限。仮の値（既定 0.5）で、検証で決め直す
	ScoreThreshold float64
}

// S3Config はS3互換オブジェクトストレージ（RustFS）の設定を保持する
type S3Config struct {
	Endpoint      string
	Region        string
	AccessKeyID   string
	SecretKey     string
	Bucket        string
	PublicBaseURL string
}

// Enabled はアップロードに必要な設定がそろっているかを返す
func (c S3Config) Enabled() bool {
	return c.Endpoint != "" && c.AccessKeyID != "" && c.SecretKey != "" && c.Bucket != ""
}

// DBConfig はDB接続の設定を保持する
type DBConfig struct {
	User          string
	Password      string
	Protocol      string
	DBName        string
	RetryCount    int
	RetryInterval time.Duration
}

// HTTPClientConfig は共有HTTPクライアントの設定を保持する
type HTTPClientConfig struct {
	Timeout time.Duration
}

var (
	CORS       CORSConfig
	Server     ServerConfig
	Board      BoardThresholds
	Schedule   ScheduleConfig
	Notify     NotifyConfig
	S3         S3Config
	DB         DBConfig
	HTTPClient HTTPClientConfig
)

func init() {
	CORS = CORSConfig{
		AllowOrigins: getEnvStringSlice("CORS_ALLOW_ORIGINS", []string{
			"https://staywatch.kajilab.net",
			"http://localhost:3000",
			"http://localhost:5173",
		}),
		AllowMethods: getEnvStringSlice("CORS_ALLOW_METHODS", []string{"GET", "POST"}),
		AllowHeaders: getEnvStringSlice("CORS_ALLOW_HEADERS", []string{
			"Content-Type",
			"Content-Length",
			"Accept-Encoding",
			"Accept",
			"Authorization",
		}),
		AllowCredentials: getEnv("CORS_ALLOW_CREDENTIALS", "true") == "true",
		MaxAge:           getEnvDuration("CORS_MAX_AGE", 24*time.Hour),
	}

	Server = ServerConfig{
		Port:           getEnv("API_PORT", "8085"),
		TrustedProxies: getEnvStringSlice("TRUSTED_PROXIES", []string{"127.0.0.1"}),
	}

	Board = BoardThresholds{
		TopN:       getEnvInt("BOARD_TOP_N", 3),
		ScoreFloor: getEnvFloat("BOARD_SCORE_FLOOR", 0.05),
		Absent:     getEnvFloat("BOARD_ABSENT_THRESHOLD", 0.2),
	}

	Schedule = ScheduleConfig{
		TopN:       getEnvInt("SCHEDULE_TOP_N", 3),
		ScoreFloor: getEnvFloat("SCHEDULE_SCORE_FLOOR", 0.05),
	}

	Notify = NotifyConfig{
		ScoreThreshold: getEnvFloat("NOTIFY_SCORE_THRESHOLD", 0.5),
	}

	S3 = S3Config{
		Endpoint:      getEnv("S3_ENDPOINT", ""),
		Region:        getEnv("S3_REGION", "us-east-1"),
		AccessKeyID:   getEnv("S3_ACCESS_KEY_ID", ""),
		SecretKey:     getEnv("S3_SECRET_ACCESS_KEY", ""),
		Bucket:        getEnv("S3_BUCKET", ""),
		PublicBaseURL: getEnv("S3_PUBLIC_BASE_URL", ""),
	}

	DB = DBConfig{
		User:          getEnv("MYSQL_USER", ""),
		Password:      getEnv("MYSQL_PASSWORD", ""),
		Protocol:      getEnv("MYSQL_PROTOCOL", ""),
		DBName:        getEnv("MYSQL_DBNAME", ""),
		RetryCount:    getEnvInt("MYSQL_CONNECT_RETRY_COUNT", 10),
		RetryInterval: getEnvDuration("MYSQL_CONNECT_RETRY_INTERVAL", 2*time.Second),
	}

	HTTPClient = HTTPClientConfig{
		Timeout: getEnvDuration("HTTP_CLIENT_TIMEOUT", 30*time.Second),
	}
}
