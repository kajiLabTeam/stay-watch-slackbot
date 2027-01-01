// Package router configures HTTP routes and middleware for the application.
package router

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/kajiLabTeam/stay-watch-slackbot/config"
	"github.com/kajiLabTeam/stay-watch-slackbot/controller"
	_ "github.com/kajiLabTeam/stay-watch-slackbot/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// errorOnlyLogger はステータスコードが400以上のリクエストのみをwに記録するミドルウェア
func errorOnlyLogger(w io.Writer) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		if raw := c.Request.URL.RawQuery; raw != "" {
			path = path + "?" + raw
		}

		c.Next()

		status := c.Writer.Status()
		if status < http.StatusBadRequest {
			return
		}

		fmt.Fprintf(w, "[GIN] %s | %3d | %13v | %15s | %-7s %s\n",
			time.Now().Format("2006/01/02 - 15:04:05"),
			status,
			time.Since(start),
			c.ClientIP(),
			c.Request.Method,
			path,
		)
	}
}

func Router() {
	gin.DisableConsoleColor()
	f, _ := os.Create("../log/server.log")
	gin.DefaultWriter = io.MultiWriter(f)
	gin.DefaultErrorWriter = io.MultiWriter(f)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(errorOnlyLogger(gin.DefaultWriter))
	_ = r.SetTrustedProxies(config.Server.TrustedProxies)

	r.Use(cors.New(cors.Config{
		// アクセスを許可したいアクセス元
		AllowOrigins: config.CORS.AllowOrigins,
		// アクセスを許可したいHTTPメソッド
		AllowMethods: config.CORS.AllowMethods,
		// 許可したいHTTPリクエストヘッダ
		AllowHeaders: config.CORS.AllowHeaders,
		// cookieなどの情報を必要とするかどうか
		AllowCredentials: config.CORS.AllowCredentials,
		// preflightリクエストの結果をキャッシュする時間
		MaxAge: config.CORS.MaxAge,
	}))

	// Slack endpoints
	r.POST("/slack/events", controller.PostSlackEvents)
	r.POST("/slack/interaction", controller.PostSlackInteraction)

	slashCommands := r.Group("/slack/command", controller.VerifySlackSignature())
	slashCommands.POST("/add_user", controller.PostRegisterUserCommand)
	slashCommands.POST("/add_event", controller.PostRegisterEventCommand)
	slashCommands.POST("/add_event_image", controller.PostRegisterEventImageCommand)
	slashCommands.POST("/add_correspond", controller.PostRegisterCorrespondCommand)
	slashCommands.POST("/list_users", controller.PostListUsersCommand)
	slashCommands.POST("/delete_user", controller.PostDeleteUserCommand)
	slashCommands.POST("/delete_ob_users", controller.PostDeleteOBUsersCommand)
	r.GET("/notification", controller.SendDM)

	// Swagger
	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// REST API endpoints
	r.POST("/api/statuses", controller.PostRegisterStatuses)
	r.GET("/api/statuses", controller.GetStatuses)
	r.GET("/api/events", controller.GetEvents)
	r.GET("/api/events/:id/probability", controller.GetEventProbability)
	r.GET("/api/activities/probabilities", controller.GetAllActivityProbabilities)
	r.POST("/api/logs", controller.PostRegisterLogs)
	r.POST("/api/users/icons/refresh", controller.PostRefreshUserIcons)
	r.GET("/api/board", controller.GetBoard)
	r.GET("/api/board/notify", controller.GetBoardNotify)
	r.PUT("/api/board/notify", controller.PutBoardNotify)
	r.GET("/api/board/notify/log", controller.GetBoardNotifyLog)
	r.GET("/api/schedule", controller.GetSchedule)
	r.GET("/api/activity-groups", controller.GetActivityGroups)
	r.GET("/api/activity-groups/:id/probabilities", controller.GetActivityGroupProbabilities)

	_ = r.Run(":" + config.Server.Port)
}
