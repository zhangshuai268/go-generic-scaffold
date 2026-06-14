package router

import (
	"github.com/julienschmidt/httprouter"
)

type App interface{}

func RegisterRoutes(r *httprouter.Router, app App) {
	// 示例：注册 API v1 路由组
	// registerParamRoutes(r, app)
	// registerStatisticsRoutes(r, app)
	// registerWorkbenchRoutes(r, app)

	// 静态文件服务示例
	// r.ServeFiles("/static/*filepath", http.Dir("./static"))
}

