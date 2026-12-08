package router

import (
	"github.com/gin-gonic/gin"
	apiv1 "github.com/lyonmu/duranki/internal/api/v1"
	"github.com/lyonmu/duranki/internal/global"
	routerv1 "github.com/lyonmu/duranki/internal/router/v1"
)

var (
	v1route = routerv1.V1Router{}
	v1api   = apiv1.ApiV1Group{}
)

func InitRouter(e *gin.Engine) {

	// Router group
	// group := e.Group(global.Cfg.RouterPrefix)

	global.Logger.Sugar().Info("router http register success")

}
