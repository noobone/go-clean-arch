user-service/
├── api/                              # 1. API 契约目录 (Protobuf)
│   └── user/
│       └── v1/
│           ├── user.proto            # Protobuf 定义文件 (message + service)
│           └── user.swagger.json     # [可选] 生成的 Swagger 文档
│
├── cmd/                              # 2. 应用入口目录 (推荐的 Go 项目结构)
│   └── main.go                       # 程序主入口
│
├── internal/                         # 3. 内部应用代码 (不对外暴露)
│   ├── domain/                       # 3.1 领域层 (核心业务)
│   │   ├── model/                    # 业务实体
│   │   │   └── user.go               # User 实体 (包含业务规则)
│   │   └── repository/               # 仓库接口 (数据操作契约)
│   │       └── user_repository.go    # UserRepository 接口
│   │
│   ├── usecase/                      # 3.2 用例层 (业务流程)
│   │   ├── service/                  # 用例实现
│   │   │   └── user_service.go       # UserService 实现 (编排业务流程)
│   │   └── dto/                      # 数据传输对象 (由 Protobuf 生成)
│   │       └── user/
│   │           └── v1/
│   │               ├── user.pb.go    # Protobuf 生成的 message 代码
│   │
│   ├── adapter/                      # 3.3 接口适配层 (内外转换)
│   │   ├── delivery/ 
│   │   │   ─── http/                     # HTTP 适配 (Gin)
│   │   │      ├── handler/              # HTTP Handler
│   │   │      │   └── user_handler.go   # UserHandler (适配用例到 HTTP)
│   │   │      └── server.go             # GinServer (实现 internal/server.Server 接口)
│   │   │
│   │   ├── grpc/                     # gRPC 适配
│   │   │   ├── handler/              # gRPC Handler
│   │   │   │   └── user_handler.go   # UserHandler (适配用例到 gRPC)
│   │   │   └── server.go             # GrpcServer (实现 internal/server.Server 接口)
│   │   │
│   │   └── repository/               # 仓库适配 (数据库)
│   │       └── mysql_user_repo.go    # MySQLUserRepo (实现 domain/repository.UserRepository)
│   │
│   ├── framework/                    # 3.4 框架驱动层 (技术实现)
│   │   └── db/                       # 数据库框架
│   │       └── mysql.go              # MySQL 连接初始化 (GORM)
│   │
│   ├── server/                       # 3.5 通用服务接口
│   │   └── server.go                 # Server 接口 (Start, Stop)
│   │
│   └── di/                           # 3.6 依赖注入 (Wire)
│       ├── provider.go               # Wire Provider 函数
│       ├── wire.go                   # Wire 配置文件
│       └── wire_gen.go               # [生成] Wire 生成的注入代码
│
├── pkg/                              # 4. 公共库 (可对外暴露)
│   ├── logger/                       # 日志工具
│   │   └── logger.go
│   └── config/                       # 配置工具
│       └── config.go
│
├── test/                             # 5. 测试目录
│   ├── mock/                         # Mock 实现
│   │   └── mock_user_repository.go   # MockUserRepository (用于单元测试)
│   └── integration/                  # 集成测试
│       └── user_service_test.go
│
├── go.mod                            # Go Modules 配置
├── go.sum                            # Go Modules 依赖锁定
├── Makefile                          # [可选] 构建脚本 (protoc, wire, test 等)
└── README.md                         # 项目说明文档