// adapter/http/gin_server.go
package http

import (
	"context"
	"net/http"

	handler "github.com/noobone/go-clean-arch/app/helloworld/internal/adapter/delivery/http/handler" // 假设你的 Handler 在这个路径下
	"github.com/noobone/go-clean-arch/app/helloworld/internal/server"

	"github.com/gin-gonic/gin"
)

// GinServer 是 Server 接口的 Gin 实现
type GinServer struct {
	engine *gin.Engine
	server *http.Server
}

// NewGinServer 创建一个新的 GinServer 实例
// 注意：这里我们注入的是 Handler，而不是在内部直接创建
func NewGinServer(userHandler *handler.UserHandler) server.Server {
	engine := gin.Default()

	// 配置路由（这部分从 framework/router 移过来）
	api := engine.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			// ... 其他路由
		}
	}

	return &GinServer{
		engine: engine,
		server: &http.Server{
			Addr:    ":8080",
			Handler: engine,
		},
	}
}

// Start 实现 Server 接口的 Start 方法
func (g *GinServer) Start() error {
	// 使用 http.Server 的 ListenAndServe 方法
	return g.server.ListenAndServe()
}

// Stop 实现 Server 接口的 Stop 方法
func (g *GinServer) Stop(ctx context.Context) error {
	// 优雅关闭
	return g.server.Shutdown(ctx)
}
