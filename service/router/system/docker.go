package system

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitDockerRouter(router *gin.RouterGroup) {
	api := api_v1.ApiGroupApp.ApiSystem.DockerApi
	// 仅登录用户可查看与控制 Docker 容器，保障外网反代安全
	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/system/docker/list", api.GetContainers)
		r.POST("/system/docker/action", api.ControlContainer)
	}
}
