package controller

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kajiLabTeam/stay-watch-slackbot/lib"
	"github.com/kajiLabTeam/stay-watch-slackbot/model"
	"github.com/kajiLabTeam/stay-watch-slackbot/notify"
	"github.com/kajiLabTeam/stay-watch-slackbot/service"
	"github.com/slack-go/slack"
)

// SendDM は対象の曜日（既定は翌日）の通知を、各ユーザに DM で送る。
// 送る活動の選び方は service.NotifyByScore（成立スコアで選び、1 行の文面にする）
func SendDM(c *gin.Context) {
	logFile, err := os.OpenFile("../log/dm_send.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to open log file")
		return
	}
	defer func() { _ = logFile.Close() }()
	logger := log.New(logFile, "", 0)

	targetWeekday, err := parseTargetWeekday(c.DefaultQuery("weekday", ""))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid weekday parameter. Use integer 0-6 (0=Monday, ..., 6=Sunday)"})
		return
	}

	notes, err := service.NotifyByScore(targetWeekday, notify.DayLabel(targetWeekday, lib.NowJST()))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to build notifications")
		return
	}
	if len(notes) == 0 {
		c.JSON(http.StatusOK, gin.H{"error": "No message found"})
		return
	}
	sent := 0
	for _, n := range notes {
		if err := sendDM(n.User, n.Message); err != nil {
			log.Printf("notification: send to %s: %v", n.User.Name, err)
			continue
		}
		sent++
		logger.Printf("[%s] 送信先: %s (SlackID: %s)\n%s\n---\n",
			lib.NowJST().Format("2006-01-02 15:04:05"), n.User.Name, n.User.SlackID, n.Message)
	}
	c.JSON(http.StatusOK, gin.H{"sent": sent, "total": len(notes)})
}

func parseTargetWeekday(param string) (time.Weekday, error) {
	if param == "" {
		tomorrow := lib.NowJST().AddDate(0, 0, 1)
		return tomorrow.Weekday(), nil
	}
	weekdayInt, err := strconv.Atoi(param)
	if err != nil || weekdayInt < 0 || weekdayInt > 6 {
		return 0, fmt.Errorf("invalid weekday: %s", param)
	}
	return time.Weekday((weekdayInt + 1) % 7), nil
}

// sendDM は user に message を DM で送る
func sendDM(user model.User, message string) error {
	if user.SlackID == "" {
		return fmt.Errorf("no Slack ID")
	}
	channel, _, _, err := api.OpenConversation(&slack.OpenConversationParameters{
		ReturnIM: true,
		Users:    []string{user.SlackID},
	})
	if err != nil {
		return err
	}
	_, _, err = api.PostMessage(channel.ID, slack.MsgOptionText(message, false))
	return err
}
