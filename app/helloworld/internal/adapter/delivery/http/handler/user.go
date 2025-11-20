// adapter/http/user_handler.go
package handler

import (
	"net/http"

	dto "github.com/noobone/go-clean-arch/api/gen/helloworld/v1"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/usecase/service"

	"github.com/gin-gonic/gin"
)

// UserHandler HTTP 处理器（适配 Gin 框架）
type UserHandler struct {
	// 依赖用例层的抽象接口（而非具体实现）
	userService *service.UserService
}

// NewUserHandler 构造函数（注入用例接口实现）
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUser 适配 HTTP POST 请求
func (h *UserHandler) CreateUser(c *gin.Context) {
	// 1. 绑定 HTTP 请求体到用例输入 DTO
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. 调用用例层的业务逻辑
	resp, err := h.userService.CreateUser(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 3. 转换用例输出 DTO 为 HTTP 响应
	c.JSON(http.StatusOK, resp)
}
