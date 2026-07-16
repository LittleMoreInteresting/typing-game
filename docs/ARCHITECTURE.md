# TypeMaster 后端架构设计 (go-kratos v2)

## 1. 项目结构

```
backend/
├── api/typemaster/v1/           # Protobuf API 定义
│   ├── auth.proto                # 认证服务 (Login, Register, GetProfile)
│   ├── auth.pb.go                # protoc 生成
│   ├── auth_grpc.pb.go           # protoc 生成
│   ├── auth_http.pb.go           # protoc 生成
│   ├── text.proto                # 文本服务 (CRUD + Daily)
│   ├── text.pb.go
│   ├── text_grpc.pb.go
│   ├── text_http.pb.go
│   ├── score.proto               # 成绩服务 (Submit, History, Leaderboard)
│   ├── score.pb.go
│   ├── score_grpc.pb.go
│   └── score_http.pb.go
├── cmd/server/
│   ├── main.go                   # 入口
│   ├── wire.go                   # Wire 注入声明
│   └── wire_gen.go               # Wire 生成
├── internal/
│   ├── conf/
│   │   ├── conf.proto            # 配置 proto
│   │   └── conf.pb.go            # protoc 生成
│   ├── biz/                      # 业务逻辑层
│   │   ├── biz.go                # ProviderSet
│   │   ├── user.go               # UserUsecase + UserRepo 接口
│   │   ├── text.go               # TextUsecase + TextRepo 接口
│   │   └── score.go              # ScoreUsecase + ScoreRepo 接口
│   ├── data/                     # 数据层 (GORM)
│   │   ├── data.go               # Data struct + NewData + ProviderSet
│   │   ├── user.go               # userRepo 实现
│   │   ├── text.go               # textRepo 实现
│   │   └── score.go              # scoreRepo 实现
│   ├── service/                  # 服务层 (Proto → Biz)
│   │   ├── service.go            # ProviderSet
│   │   ├── auth.go               # AuthService
│   │   ├── text.go               # TextService
│   │   └── score.go              # ScoreService
│   ├── server/                   # 服务器层
│   │   ├── server.go             # ProviderSet + NewHTTPServer
│   │   └── http.go               # 路由注册 + 中间件
│   └── pkg/
│       ├── jwt/jwt.go            # JWT 工具
│       └── middleware/auth.go    # JWT 认证中间件
├── configs/config.yaml           # 配置文件
├── migrations/001_init.sql       # 数据库初始化 + 种子数据
├── third_party/                  # proto 第三方依赖
├── go.mod
├── go.sum
├── Makefile
└── Dockerfile
```

## 2. Proto API 设计

### auth.proto
```protobuf
service AuthService {
  rpc Register(RegisterRequest) returns (RegisterReply);
  rpc Login(LoginRequest) returns (LoginReply);
  rpc GetProfile(GetProfileRequest) returns (GetProfileReply);
}
```
- POST /api/v1/auth/register
- POST /api/v1/auth/login
- GET  /api/v1/auth/profile (需认证)

### text.proto
```protobuf
service TextService {
  rpc ListTexts(ListTextsRequest) returns (ListTextsReply);
  rpc GetText(GetTextRequest) returns (GetTextReply);
  rpc CreateText(CreateTextRequest) returns (CreateTextReply);      // 管理员
  rpc UpdateText(UpdateTextRequest) returns (UpdateTextReply);       // 管理员
  rpc DeleteText(DeleteTextRequest) returns (DeleteTextReply);      // 管理员
  rpc GetDailyText(GetDailyTextRequest) returns (GetDailyTextReply);
}
```

### score.proto
```protobuf
service ScoreService {
  rpc SubmitScore(SubmitScoreRequest) returns (SubmitScoreReply);     // 需认证
  rpc GetScoreHistory(GetScoreHistoryRequest) returns (GetScoreHistoryReply); // 需认证
  rpc GetLeaderboard(GetLeaderboardRequest) returns (GetLeaderboardReply);
}
```

### conf.proto
```protobuf
message Config {
  message Bootstrap { Server server = 1; Data data = 2; Auth auth = 3; }
  message Server { string addr = 1; int64 timeout = 2; }
  message Data { string driver = 1; string source = 2; }
  message Auth { string jwt_secret = 1; int64 expire_hours = 2; }
  Bootstrap bootstrap = 1;
}
```

## 3. 数据库设计

### users
| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 主键 |
| username | VARCHAR(50) UNIQUE | 用户名 |
| email | VARCHAR(100) UNIQUE | 邮箱 |
| password_hash | VARCHAR(255) | bcrypt 哈希 |
| role | VARCHAR(20) DEFAULT 'user' | 角色 (user/admin) |
| created_at | TIMESTAMPTZ | 创建时间 |
| updated_at | TIMESTAMPTZ | 更新时间 |

### texts
| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 主键 |
| content | TEXT NOT NULL | 文本内容 |
| difficulty | VARCHAR(20) NOT NULL | easy/medium/hard |
| tags | TEXT[] | 标签数组 |
| is_active | BOOLEAN DEFAULT true | 是否启用 |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

### scores
| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 主键 |
| user_id | BIGINT FK | 用户 ID |
| text_id | BIGINT FK | 文本 ID |
| wpm | INT | 每分钟单词数 |
| accuracy | NUMERIC(5,2) | 准确率 % |
| duration_ms | INT | 用时(毫秒) |
| error_count | INT | 错误字符数 |
| char_count | INT | 总字符数 |
| correct_count | INT | 正确字符数 |
| difficulty | VARCHAR(20) | 难度 |
| created_at | TIMESTAMPTZ | |

索引: scores(user_id, created_at DESC), scores(wpm DESC)

## 4. 分层架构

### biz 层
- 定义 Repo 接口 (UserRepo, TextRepo, ScoreRepo)
- Usecase 包含业务逻辑，依赖 Repo 接口
- 不依赖具体数据库实现

### data 层
- 实现 biz 层定义的 Repo 接口
- 使用 GORM 操作 PostgreSQL
- Data struct 持有 *gorm.DB

### service 层
- 实现 proto 生成的 ServiceServer 接口
- 将 proto 请求转换为 biz 层调用
- 将 biz 层返回值转换为 proto 响应

### server 层
- NewHTTPServer: 创建 Kratos HTTP server
- 注册 Service handler
- 应用 JWT 中间件（对需要认证的路由）
- CORS 支持

## 5. Wire DI 设计

```
ProviderSet:
  - conf: NewConfig (从 YAML 加载)
  - data: NewData, NewUserRepo, NewTextRepo, NewScoreRepo
  - biz: NewUserUsecase, NewTextUsecase, NewScoreUsecase
  - service: NewAuthService, NewTextService, NewScoreService
  - server: NewHTTPServer

wire.Build(all providers) → *kratos.App
```

## 6. 依赖包列表

```
github.com/go-kratos/kratos/v2
google.golang.org/protobuf
google.golang.org/grpc
github.com/google/wire
gorm.io/gorm
gorm.io/driver/postgres
github.com/golang-jwt/jwt/v5
golang.org/x/crypto (bcrypt)
github.com/go-kratos/config (YAML config)
```

## 7. 任务列表

| 序号 | 任务 | 依赖 |
|------|------|------|
| T1 | 编写 proto 文件 (4个) | - |
| T2 | 初始化 go.mod + 编译 proto | T1 |
| T3 | 实现 conf 层 (config 加载) | T2 |
| T4 | 实现 biz 层 (3个 Usecase + Repo 接口) | T3 |
| T5 | 实现 data 层 (3个 Repo + Data struct) | T4 |
| T6 | 实现 pkg/jwt + pkg/middleware | T3 |
| T7 | 实现 service 层 (3个 Service) | T4,T5 |
| T8 | 实现 server 层 (HTTP + 路由 + 中间件) | T6,T7 |
| T9 | 实现 wire.go + 生成 wire_gen.go | T8 |
| T10 | 实现 main.go | T9 |
| T11 | 配置文件 + 迁移 SQL | T10 |
| T12 | go mod tidy + go vet + go build | T11 |
| T13 | 单元测试 | T12 |
