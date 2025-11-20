// adapter/repository/mysql_user_repo.go
package repository

import (
	"github.com/noobone/go-clean-arch/app/helloworld/internal/domain/model"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/domain/repository"
	"gorm.io/gorm"
)

// UserDO GORM 模型（数据库表映射）
type UserDO struct {
	ID    string `gorm:"primaryKey;type:varchar(36)"`
	Name  string `gorm:"type:varchar(50)"`
	Email string `gorm:"type:varchar(100);uniqueIndex"`
	Age   int64  `gorm:"type:int"`
}

// TableName 指定数据库表名
func (UserDO) TableName() string {
	return "user"
}

// MySQLUserRepo 仓库实现（适配 MySQL + GORM）
type MySQLUserRepo struct {
	db *gorm.DB // 依赖框架层的数据库连接
}

// NewMySQLUserRepo 构造函数（注入数据库连接）
func NewMySQLUserRepo(db *gorm.DB) repository.UserRepository {
	return &MySQLUserRepo{
		db: db,
	}
}

// Save 实现仓库接口的 Save 方法
func (r *MySQLUserRepo) Save(user *model.User) error {
	// 转换领域实体为 GORM 模型（适配数据库表结构）
	dbUser := &UserDO{
		Name:  user.Name,
		Email: user.Email,
		Age:   user.Age,
	}
	return r.db.Create(dbUser).Error
}

// FindByID 实现仓库接口的 FindByID 方法
func (r *MySQLUserRepo) FindByID(id string) (*model.User, error) {
	var userDO UserDO
	err := r.db.Where("id = ?", id).First(&userDO).Error
	if err != nil {
		return nil, err
	}
	// 转换 GORM 模型为领域实体
	return &model.User{
		Name:  userDO.Name,
		Email: userDO.Email,
		Age:   userDO.Age,
	}, nil
}

// FindByEmail 实现仓库接口的 FindByEmail 方法
func (r *MySQLUserRepo) FindByEmail(email string) (*model.User, error) {
	var userDO UserDO
	err := r.db.Where("email = ?", email).First(&userDO).Error
	if err != nil {
		return nil, err
	}
	return &model.User{
		Name:  userDO.Name,
		Email: userDO.Email,
		Age:   userDO.Age,
	}, nil
}

// Delete 实现仓库接口的 Delete 方法
func (r *MySQLUserRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&UserDO{}).Error
}
