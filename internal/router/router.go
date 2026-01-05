package router

import (
	"tmp/internal/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter(userController *controller.UserController, notificationController *controller.NotificationController) *gin.Engine {
	r := gin.Default()

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API路由组
	api := r.Group("/api")
	{
		// 用户相关路由
		user := api.Group("/user")
		{
			user.POST("/register", userController.Register)
			user.POST("/queryById", userController.QueryById)
		}

		// 通知相关路由
		notification := api.Group("/notification")
		{
			notification.POST("/create", notificationController.CreateNotification)
		}
	}

	return r
}
