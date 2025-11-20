# 领域服务（Domain Service）详解

## 一、什么是领域服务？

领域服务是 DDD（领域驱动设计）中的一个重要概念，用于处理**不适合放在实体（Entity）中的业务逻辑**。

### 何时使用领域服务？

1. **跨实体的业务逻辑**：操作涉及多个实体
2. **无状态的业务规则**：不属于任何单一实体的业务规则
3. **复杂的业务计算**：需要多个实体协作完成的计算

### 领域服务 vs 应用服务（Usecase）

| 特性 | 领域服务（Domain Service） | 应用服务（Usecase） |
|------|---------------------------|-------------------|
| 位置 | Domain 层 | Usecase 层 |
| 职责 | 核心业务规则和逻辑 | 编排业务流程 |
| 依赖 | 只依赖 Domain 层 | 依赖 Domain 层 |
| 示例 | 密码加密、转账逻辑 | 用户注册流程、订单创建流程 |

## 二、完整示例文件

### 文件：`internal/domain/service/user_service.go`

```go
package service

import (
    "context"
    "errors"
    "time"
    
    "user-service/internal/domain/entity"
)

// UserService 用户领域服务接口
// 
// 作用：定义用户相关的核心业务规则和逻辑
// 这些逻辑不适合放在 User 实体中，因为它们：
// 1. 可能涉及多个实体
// 2. 需要外部依赖（如密码加密）
// 3. 是无状态的业务规则
type UserService interface {
    // ValidatePassword 验证密码强度
    // 业务规则：密码必须至少8位，包含大小写字母和数字
    ValidatePassword(password string) error
    
    // HashPassword 对密码进行哈希加密
    // 业务规则：使用 bcrypt 算法，cost 为 12
    HashPassword(password string) (string, error)
    
    // ComparePassword 比较密码是否匹配
    // 用于登录验证
    ComparePassword(hashedPassword, plainPassword string) error
    
    // CanUserPerformAction 检查用户是否有权限执行某个操作
    // 业务规则：根据用户角色和状态判断
    CanUserPerformAction(ctx context.Context, user *entity.User, action string) bool
    
    // IsEmailDomainAllowed 检查邮箱域名是否在允许列表中
    // 业务规则：某些企业可能只允许特定域名注册
    IsEmailDomainAllowed(email string) bool
    
    // CalculateUserLevel 计算用户等级
    // 业务规则：根据用户积分、注册时长等计算等级
    CalculateUserLevel(user *entity.User) int
    
    // ShouldSendWelcomeEmail 判断是否应该发送欢迎邮件
    // 业务规则：新注册且邮箱已验证的用户发送
    ShouldSendWelcomeEmail(user *entity.User) bool
    
    // GenerateUsername 生成用户名
    // 业务规则：基于邮箱或手机号生成唯一用户名
    GenerateUsername(email string, existingUsernames []string) string
}

// 领域错误定义
var (
    ErrPasswordTooShort       = errors.New("密码长度不能少于8位")
    ErrPasswordNoUpperCase    = errors.New("密码必须包含大写字母")
    ErrPasswordNoLowerCase    = errors.New("密码必须包含小写字母")
    ErrPasswordNoNumber       = errors.New("密码必须包含数字")
    ErrPasswordHashFailed     = errors.New("密码加密失败")
    ErrPasswordMismatch       = errors.New("密码不匹配")
    ErrEmailDomainNotAllowed  = errors.New("该邮箱域名不允许注册")
    ErrUserInactive           = errors.New("用户账号未激活")
    ErrUserBanned             = errors.New("用户账号已被封禁")
)

// UserStatus 用户状态枚举
type UserStatus string

const (
    UserStatusActive   UserStatus = "active"
    UserStatusInactive UserStatus = "inactive"
    UserStatusBanned   UserStatus = "banned"
    UserStatusDeleted  UserStatus = "deleted"
)

// UserRole 用户角色枚举
type UserRole string

const (
    UserRoleAdmin     UserRole = "admin"
    UserRoleModerator UserRole = "moderator"
    UserRoleUser      UserRole = "user"
    UserRoleGuest     UserRole = "guest"
)

// Action 用户可执行的操作
type Action string

const (
    ActionCreatePost   Action = "create_post"
    ActionEditPost     Action = "edit_post"
    ActionDeletePost   Action = "delete_post"
    ActionBanUser      Action = "ban_user"
    ActionViewContent  Action = "view_content"
)
```

### 文件：`internal/domain/service/user_service_impl.go`

```go
package service

import (
    "context"
    "fmt"
    "regexp"
    "strings"
    "time"
    
    "golang.org/x/crypto/bcrypt"
    
    "user-service/internal/domain/entity"
)

// userServiceImpl 用户领域服务的实现
// 注意：这是领域服务的具体实现，包含纯粹的业务逻辑
type userServiceImpl struct {
    allowedEmailDomains []string // 允许的邮箱域名列表
    bcryptCost          int      // bcrypt 加密强度
}

// NewUserService 创建用户领域服务实例
func NewUserService(allowedDomains []string) UserService {
    if len(allowedDomains) == 0 {
        // 默认允许所有域名
        allowedDomains = []string{"*"}
    }
    
    return &userServiceImpl{
        allowedEmailDomains: allowedDomains,
        bcryptCost:          12, // bcrypt 推荐的 cost 值
    }
}

// ValidatePassword 验证密码强度
func (s *userServiceImpl) ValidatePassword(password string) error {
    // 业务规则1：长度检查
    if len(password) < 8 {
        return ErrPasswordTooShort
    }
    
    // 业务规则2：必须包含大写字母
    hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
    if !hasUpper {
        return ErrPasswordNoUpperCase
    }
    
    // 业务规则3：必须包含小写字母
    hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
    if !hasLower {
        return ErrPasswordNoLowerCase
    }
    
    // 业务规则4：必须包含数字
    hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
    if !hasNumber {
        return ErrPasswordNoNumber
    }
    
    return nil
}

// HashPassword 对密码进行哈希加密
func (s *userServiceImpl) HashPassword(password string) (string, error) {
    // 使用 bcrypt 算法加密
    hashedBytes, err := bcrypt.GenerateFromPassword(
        []byte(password),
        s.bcryptCost,
    )
    if err != nil {
        return "", fmt.Errorf("%w: %v", ErrPasswordHashFailed, err)
    }
    
    return string(hashedBytes), nil
}

// ComparePassword 比较密码是否匹配
func (s *userServiceImpl) ComparePassword(hashedPassword, plainPassword string) error {
    err := bcrypt.CompareHashAndPassword(
        []byte(hashedPassword),
        []byte(plainPassword),
    )
    if err != nil {
        return ErrPasswordMismatch
    }
    
    return nil
}

// CanUserPerformAction 检查用户是否有权限执行某个操作
func (s *userServiceImpl) CanUserPerformAction(
    ctx context.Context,
    user *entity.User,
    action string,
) bool {
    // 业务规则1：检查用户状态
    if user.Status == string(UserStatusBanned) {
        return false
    }
    
    if user.Status == string(UserStatusInactive) {
        // 未激活用户只能查看内容
        return action == string(ActionViewContent)
    }
    
    // 业务规则2：根据角色判断权限
    switch UserRole(user.Role) {
    case UserRoleAdmin:
        // 管理员可以执行所有操作
        return true
        
    case UserRoleModerator:
        // 版主可以管理内容，但不能封禁用户
        return action != string(ActionBanUser)
        
    case UserRoleUser:
        // 普通用户只能创建和编辑自己的内容
        return action == string(ActionCreatePost) ||
               action == string(ActionEditPost) ||
               action == string(ActionViewContent)
        
    case UserRoleGuest:
        // 访客只能查看
        return action == string(ActionViewContent)
        
    default:
        return false
    }
}

// IsEmailDomainAllowed 检查邮箱域名是否在允许列表中
func (s *userServiceImpl) IsEmailDomainAllowed(email string) bool {
    // 允许所有域名
    if len(s.allowedEmailDomains) == 1 && s.allowedEmailDomains[0] == "*" {
        return true
    }
    
    // 提取邮箱域名
    parts := strings.Split(email, "@")
    if len(parts) != 2 {
        return false
    }
    domain := parts[1]
    
    // 检查是否在允许列表中
    for _, allowedDomain := range s.allowedEmailDomains {
        if domain == allowedDomain {
            return true
        }
    }
    
    return false
}

// CalculateUserLevel 计算用户等级
func (s *userServiceImpl) CalculateUserLevel(user *entity.User) int {
    level := 1
    
    // 业务规则1：根据积分计算基础等级
    points := user.Points
    if points >= 10000 {
        level = 5
    } else if points >= 5000 {
        level = 4
    } else if points >= 1000 {
        level = 3
    } else if points >= 100 {
        level = 2
    }
    
    // 业务规则2：注册时长加成
    daysSinceRegistration := time.Since(user.CreatedAt).Hours() / 24
    if daysSinceRegistration >= 365 {
        level++ // 注册满一年，等级+1
    }
    
    // 业务规则3：邮箱验证加成
    if user.EmailVerified {
        level++
    }
    
    // 最高等级限制
    if level > 10 {
        level = 10
    }
    
    return level
}

// ShouldSendWelcomeEmail 判断是否应该发送欢迎邮件
func (s *userServiceImpl) ShouldSendWelcomeEmail(user *entity.User) bool {
    // 业务规则：新注册（24小时内）且邮箱已验证的用户发送
    isNewUser := time.Since(user.CreatedAt).Hours() < 24
    return isNewUser && user.EmailVerified
}

// GenerateUsername 生成用户名
func (s *userServiceImpl) GenerateUsername(
    email string,
    existingUsernames []string,
) string {
    // 从邮箱提取基础用户名
    parts := strings.Split(email, "@")
    baseUsername := parts[0]
    
    // 清理特殊字符
    reg := regexp.MustCompile(`[^a-zA-Z0-9_]`)
    baseUsername = reg.ReplaceAllString(baseUsername, "_")
    
    // 检查是否已存在
    username := baseUsername
    counter := 1
    
    for s.usernameExists(username, existingUsernames) {
        username = fmt.Sprintf("%s_%d", baseUsername, counter)
        counter++
    }
    
    return username
}

// usernameExists 检查用户名是否已存在（辅助方法）
func (s *userServiceImpl) usernameExists(
    username string,
    existingUsernames []string,
) bool {
    for _, existing := range existingUsernames {
        if existing == username {
            return true
        }
    }
    return false
}
```

## 三、文件意义和使用场景

### 3.1 为什么需要领域服务？

**问题**：以下业务逻辑应该放在哪里？

```go
// ❌ 不好的做法：放在实体中
type User struct {
    ID       string
    Email    string
    Password string
}

func (u *User) HashPassword() error {
    // 实体不应该知道如何加密密码
    // 这是技术细节，不是业务属性
}

// ✅ 好的做法：放在领域服务中
type UserService interface {
    HashPassword(password string) (string, error)
}
```

### 3.2 实际使用示例

在 Usecase 层中使用领域服务：

```go
// internal/usecase/user_usecase.go
package usecase

import (
    "context"
    "user-service/internal/domain/entity"
    "user-service/internal/domain/repository"
    "user-service/internal/domain/service"
)

type UserUsecase struct {
    userRepo    repository.UserRepository
    userService service.UserService  // 注入领域服务
}

func (uc *UserUsecase) Register(
    ctx context.Context,
    email, password string,
) error {
    // 1. 使用领域服务验证密码
    if err := uc.userService.ValidatePassword(password); err != nil {
        return err
    }
    
    // 2. 使用领域服务检查邮箱域名
    if !uc.userService.IsEmailDomainAllowed(email) {
        return service.ErrEmailDomainNotAllowed
    }
    
    // 3. 使用领域服务加密密码
    hashedPassword, err := uc.userService.HashPassword(password)
    if err != nil {
        return err
    }
    
    // 4. 创建用户实体
    user := &entity.User{
        Email:    email,
        Password: hashedPassword,
        Status:   string(service.UserStatusInactive),
        Role:     string(service.UserRoleUser),
    }
    
    // 5. 保存到数据库
    return uc.userRepo.Create(ctx, user)
}
```

### 3.3 依赖注入配置

```go
// internal/infrastructure/di/wire.go
//go:build wireinject
// +build wireinject

package di

import (
    "github.com/google/wire"
    "user-service/internal/domain/service"
    "user-service/internal/usecase"
)

func InitializeUserUsecase() *usecase.UserUsecase {
    wire.Build(
        // 领域服务
        wire.Bind(new(service.UserService), new(*service.userServiceImpl)),
        service.NewUserService,
        
        // 仓储
        // ...
        
        // 用例
        usecase.NewUserUsecase,
    )
    return nil
}
```

## 四、总结

### 领域服务的关键特征

1. **位置**：`internal/domain/service/`
2. **职责**：核心业务规则和逻辑
3. **依赖**：只依赖 Domain 层的实体和值对象
4. **无状态**：不保存业务状态，只处理业务逻辑
5. **可测试**：易于编写单元测试

### 何时使用领域服务？

✅ **应该使用**：
- 密码加密/验证
- 权限检查
- 业务规则验证
- 跨实体的计算逻辑

❌ **不应该使用**：
- 数据库操作（应该在 Repository）
- HTTP 请求处理（应该在 Handler）
- 业务流程编排（应该在 Usecase）
- 外部服务调用（应该在 Adapter）

### 与其他层的关系

```
Handler (适配器层)
    ↓ 调用
Usecase (用例层)
    ↓ 调用
Domain Service (领域服务) + Repository (仓储接口)
    ↓ 操作
Entity (实体)
```

领域服务是 Clean Architecture 中保持业务逻辑纯净的关键组件！
