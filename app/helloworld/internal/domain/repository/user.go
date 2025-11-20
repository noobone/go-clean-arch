package repository

import "github.com/noobone/go-clean-arch/app/helloworld/internal/domain/model"

// UserRepository 定义用户数据操作的接口
type UserRepository interface {
	Save(user *model.User) error
	FindByEmail(email string) (*model.User, error)
	Delete(id string) error
}
