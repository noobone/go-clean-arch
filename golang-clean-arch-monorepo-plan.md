# Golang Clean Architecture + Monorepo 项目规划

## 一、整体架构概述

本项目采用 Clean Architecture（清洁架构）设计理念，结合 Monorepo 多仓库管理模式，实现高内聚、低耦合、易测试、易维护的微服务架构。

### 核心设计原则

1. **依赖倒置**：内层不依赖外层，外层依赖内层
2. **关注点分离**：业务逻辑与技术实现分离
3. **可测试性**：每一层都可以独立测试
4. **框架独立**：业务逻辑不依赖特定框架

## 二、Monorepo 目录结构

```
project-root/
├── .github/                    # GitHub Actions CI/CD 配置
│   └── workflows/
│       ├── ci.yml
│       └── deploy.yml
├── apps/                       # 应用服务目录（微服务）
│   ├── user-service/          # 用户服务
│   ├── order-service/         # 订单服务
│   └── payment-service/       # 支付服务
├── pkg/                        # 共享包目录
│   ├── logger/                # 日志包
│   ├── database/              # 数据库连接包
│   ├── cache/                 # 缓存包
│   ├── middleware/            # 中间件包
│   ├── validator/             # 验证器包
│   └── utils/                 # 工具函数包
├── proto/                      # Protocol Buffers 定义（gRPC）
│   ├── user/
│   ├── order/
│   └── payment/
├── scripts/                    # 脚本目录
│   ├── build.sh               # 构建脚本
│   ├── test.sh                # 测试脚本
│   └── migrate.sh             # 数据库迁移脚本
├── deployments/                # 部署配置
│   ├── docker/                # Docker 配置
│   │   └── Dockerfile.*
│   └── k8s/                   # Kubernetes 配置
│       ├── user-service/
│       ├── order-service/
│       └── payment-service/
├── docs/                       # 文档目录
│   ├── architecture.md        # 架构文档
│   ├── api.md                 # API 文档
│   └── development.md         # 开发指南
├── go.work                     # Go Workspace 配置
├── go.work.sum
├── Makefile                    # Make 命令集合
└── README.md                   # 项目说明
```

## 三、单个服务的 Clean Architecture 结构

以 `apps/user-service` 为例：

```
apps/user-service/
├── cmd/                        # 应用入口
│   └── main.go                # 主程序入口
├── internal/                   # 私有代码（不可被外部导入）
│   ├── domain/                # 领域层（最内层，核心业务逻辑）
│   │   ├── entity/            # 实体
│   │   │   └── user.go
│   │   ├── repository/        # 仓储接口定义
│   │   │   └── user_repository.go
│   │   └── service/           # 领域服务接口
│   │       └── user_service.go
│   ├── usecase/               # 用例层（应用业务逻辑）
│   │   ├── user_usecase.go    # 用例实现
│   │   └── dto/               # 数据传输对象
│   │       ├── user_request.go
│   │       └── user_response.go
│   ├── adapter/               # 适配器层（接口适配）
│   │   ├── handler/           # HTTP/gRPC 处理器
│   │   │   ├── http/
│   │   │   │   └── user_handler.go
│   │   │   └── grpc/
│   │   │       └── user_grpc.go
│   │   ├── repository/        # 仓储实现
│   │   │   ├── postgres/
│   │   │   │   └── user_repository.go
│   │   │   └── mongodb/
│   │   │       └── user_repository.go
│   │   └── external/          # 外部服务适配器
│   │       └── email_service.go
│   └── infrastructure/        # 基础设施层
│       ├── config/            # 配置
│       │   └── config.go
│       ├── database/          # 数据库连接
│       │   └── postgres.go
│       ├── cache/             # 缓存
│       │   └── redis.go
│       ├── router/            # 路由配置
│       │   └── router.go
│       └── di/                # 依赖注入
│           └── wire.go        # Wire 依赖注入配置
├── migrations/                 # 数据库迁移文件
│   ├── 000001_create_users_table.up.sql
│   └── 000001_create_users_table.down.sql
├── test/                       # 测试文件
│   ├── integration/           # 集成测试
│   └── e2e/                   # 端到端测试
├── configs/                    # 配置文件
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
├── go.mod                      # Go 模块定义
├── go.sum
├── Dockerfile
└── README.md
```

## 四、各层职责详解

### 4.1 Domain Layer（领域层）

**位置**：`internal/domain/`

**职责**：
- 定义核心业务实体（Entity）
- 定义业务规则和领域逻辑
- 定义仓储接口（Repository Interface）
- 不依赖任何外层，完全独立

**示例**：
```go
// internal/domain/entity/user.go
type User struct {
    ID        string
    Email     string
    Password  string
    CreatedAt time.Time
}

// internal/domain/repository/user_repository.go
type UserRepository interface {
    Create(ctx context.Context, user *entity.User) error
    FindByID(ctx context.Context, id string) (*entity.User, error)
    FindByEmail(ctx context.Context, email string) (*entity.User, error)
}
```

### 4.2 Usecase Layer（用例层）

**位置**：`internal/usecase/`

**职责**：
- 实现应用业务逻辑
- 编排领域对象和服务
- 定义 DTO（数据传输对象）
- 依赖领域层接口

**示例**：
```go
// internal/usecase/user_usecase.go
type UserUsecase struct {
    userRepo repository.UserRepository
}

func (u *UserUsecase) Register(ctx context.Context, req dto.RegisterRequest) error {
    // 业务逻辑实现
}
```

### 4.3 Adapter Layer（适配器层）

**位置**：`internal/adapter/`

**职责**：
- 实现接口适配（HTTP、gRPC、CLI 等）
- 实现仓储具体实现（PostgreSQL、MongoDB 等）
- 适配外部服务
- 依赖用例层

**子目录**：
- `handler/`：处理外部请求
- `repository/`：数据持久化实现
- `external/`：外部服务调用

### 4.4 Infrastructure Layer（基础设施层）

**位置**：`internal/infrastructure/`

**职责**：
- 配置管理
- 数据库连接
- 缓存连接
- 路由配置
- 依赖注入容器

## 五、共享包（pkg/）设计

```
pkg/
├── logger/                     # 统一日志包
│   ├── logger.go
│   └── zap.go
├── database/                   # 数据库连接包
│   ├── postgres.go
│   └── mongodb.go
├── cache/                      # 缓存包
│   └── redis.go
├── middleware/                 # 中间件
│   ├── auth.go
│   ├── cors.go
│   ├── ratelimit.go
│   └── recovery.go
├── validator/                  # 验证器
│   └── validator.go
├── errors/                     # 错误处理
│   ├── errors.go
│   └── codes.go
├── response/                   # 统一响应格式
│   └── response.go
└── utils/                      # 工具函数
    ├── hash.go
    ├── jwt.go
    └── uuid.go
```

## 六、依赖管理（Go Workspace）

使用 Go 1.18+ 的 Workspace 特性管理 Monorepo：

**go.work 示例**：
```go
go 1.21

use (
    ./apps/user-service
    ./apps/order-service
    ./apps/payment-service
    ./pkg/logger
    ./pkg/database
    ./pkg/cache
)
```

## 七、技术栈建议

### 核心框架
- **Web 框架**：Gin / Fiber / Echo
- **gRPC**：google.golang.org/grpc
- **依赖注入**：Wire / Fx
- **配置管理**：Viper
- **日志**：Zap / Zerolog

### 数据层
- **ORM**：GORM / Ent
- **数据库迁移**：golang-migrate
- **缓存**：go-redis

### 测试
- **单元测试**：testing + testify
- **Mock**：gomock / mockery
- **集成测试**：testcontainers-go

### 工具
- **API 文档**：Swagger (swaggo)
- **代码检查**：golangci-lint
- **代码生成**：Wire, protoc

## 八、开发工作流

### 8.1 初始化项目
```bash
# 创建 workspace
go work init

# 添加模块
go work use ./apps/user-service
go work use ./pkg/logger
```

### 8.2 添加新服务
```bash
# 使用脚本创建新服务骨架
make new-service name=product-service
```

### 8.3 构建和测试
```bash
# 构建所有服务
make build-all

# 测试所有服务
make test-all

# 运行特定服务
make run service=user-service
```

## 九、最佳实践

1. **接口优先**：先定义接口，再实现具体逻辑
2. **依赖注入**：使用 Wire 自动生成依赖注入代码
3. **错误处理**：统一错误码和错误处理机制
4. **日志规范**：结构化日志，统一日志级别
5. **配置分离**：开发、测试、生产环境配置分离
6. **测试覆盖**：每层都编写单元测试，关键流程编写集成测试
7. **文档维护**：API 文档自动生成，架构文档及时更新

## 十、目录命名约定

- **小写 + 下划线**：文件名使用 `user_service.go`
- **小写 + 连字符**：目录名使用 `user-service`
- **驼峰命名**：Go 代码中的标识符使用 `UserService`
- **复数形式**：集合目录使用复数 `entities`, `handlers`

## 十一、下一步行动

1. 创建基础目录结构
2. 初始化 Go Workspace
3. 创建共享包（pkg/）
4. 实现第一个服务（user-service）作为模板
5. 配置 CI/CD 流程
6. 编写开发文档

---

**文档版本**：v1.0  
**创建日期**：2025-11-18  
**维护者**：开发团队
