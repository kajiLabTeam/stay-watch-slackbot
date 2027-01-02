package main

import (
	"github.com/kajiLabTeam/stay-watch-slackbot/router"
	"github.com/kajiLabTeam/stay-watch-slackbot/service"
)

// @title Stay Watch Slackbot API
// @version 1.0
// @description 研究室の来訪予測・活動管理のためのAPI
// @BasePath /
func main() {
	// ダッシュボードの通知を毎分判定する
	go service.RunBoardNoticeLoop()
	router.Router()
}
