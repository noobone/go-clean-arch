// internal/server/server.go
package server

import "context"

// Server 定义了一个通用的服务接口
type Server interface {
	// Start 启动服务，该方法会阻塞直到服务停止或发生错误
	Start() error
	// Stop 优雅地停止服务
	Stop(ctx context.Context) error
}
