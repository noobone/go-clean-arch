package svcsrv

import (
	"context"

	v1 "github.com/noobone/go-clean-arch/api/gen/helloworld/v1"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/usecase/service"
)

// UserServiceServer
type UserServiceServer struct {
	v1.UnimplementedUserServiceServer
	// 依赖用例层的抽象接口（而非具体实现）
	userService *service.UserService
}

// NewUserServiceServer 构造函数（注入用例接口实现）
func NewUserServiceServer(userService *service.UserService) *UserServiceServer {
	return &UserServiceServer{
		userService: userService,
	}
}

// CreateUser 适配 grpc 接口
func (us *UserServiceServer) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.CreateUserResponse, error) {
	return us.userService.CreateUser(req)
}
