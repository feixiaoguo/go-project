package controller

import (
	"net/http"

	"tmp/internal/service"

	"github.com/gin-gonic/gin"
)

type NotificationController struct {
	notificationService service.NotificationService
}

func NewNotificationController(notificationService service.NotificationService) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
	}
}

// CreateNotification 创建通知
// @Summary 创建通知
// @Description 创建通知接口，接收接收者用户ID、通知标题、通知内容、通知类型
// @Tags 通知
// @Accept json
// @Produce json
// @Param request body service.CreateNotificationRequest true "通知信息"
// @Success 200 {object} service.CreateNotificationResponse
// @Failure 400 {object} map[string]interface{}
// @Router /api/notification/create [post]
func (c *NotificationController) CreateNotification(ctx *gin.Context) {
	var req service.CreateNotificationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	resp, err := c.notificationService.CreateNotification(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "通知创建成功",
		"data":    resp,
	})
}
