// usecase/service/user_service.go
package service

import (
	"errors"

	v1 "github.com/noobone/go-clean-arch/api/gen/helloworld/v1"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/domain/model"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/domain/repository"
)

// UserService 用例实现
type UserService struct {
	// 依赖领域层的抽象接口（而非具体实现）
	userRepo repository.UserRepository
}

// NewUserService 构造函数（依赖注入：传入仓库接口实现）
func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser 编排“创建用户”的业务流程
func (s *UserService) CreateUser(req *v1.CreateUserRequest) (*v1.CreateUserResponse, error) {
	// 1. 校验邮箱是否已存在（调用仓库抽象接口）
	existingUser, _ := s.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// 2. 调用领域实体的工厂方法（保证业务规则）
	user, err := model.NewUser(req.Name, req.Email, req.Age)
	if err != nil {
		return nil, err
	}

	// 3. 保存用户（调用仓库抽象接口）
	err = s.userRepo.Save(user)
	if err != nil {
		return nil, errors.New("failed to save user")
	}

	// 4. 转换领域实体为用例输出 v1
	return &v1.CreateUserResponse{
		Name:  user.Name,
		Email: user.Email,
		Age:   user.Age,
		Msg:   "user created successfully",
	}, nil
}
