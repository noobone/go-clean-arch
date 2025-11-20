package model

import (
	"errors"
	"strings"
)

// User 用户模型
type User struct {
	Name  string
	Email string
	Age   int64
}

// NewUser 创建用户
func NewUser(name, email string, age int64) (*User, error) {
	if name == "" {
		return nil, errors.New("name cannot be empty")
	}
	if email == "" || !isValidEmail(email) {
		return nil, errors.New("invalid email")
	}
	if age < 0 || age > 120 {
		return nil, errors.New("invalid age")
	}

	return &User{
		Name:  name,
		Email: email,
		Age:   age,
	}, nil
}

// 辅助函数：简单校验邮箱格式
func isValidEmail(email string) bool {
	return strings.Contains(email, "@")
}
