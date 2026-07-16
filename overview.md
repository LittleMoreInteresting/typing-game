# TypeMaster 后端 — go-kratos v2 交付概述

## TL;DR
基于 go-kratos v2 框架从零搭建了 TypeMaster 打字游戏的后端服务，包含 protobuf API 定义、Wire DI、四层架构（biz→data→service→server）、JWT 认证中间件和 PostgreSQL 数据层。**21 个单元测试全部通过，go vet 无错误，二进制编译成功。**

## 交付概览

| 项目 | 数据 |
|------|------|
| 交付状态 | ✅ 完成 |
| 源文件数 | 45（含 proto 编译生成 10 个） |
| 手写源文件 | 25 个 |
| 测试用例 | 21 个，**全部 PASS** |
| `go vet` | ✅ 通过 |
| `go build` | ✅ 成功（28MB 二进制） |
| 已知问题 | 0 |

## 技术架构

```
backend/
├── api/typemaster/v1/           # Protobuf API（3 proto → 9 生成文件）
│   ├── auth.proto               #   AuthService: Register, Login, GetProfile
│   ├── text.proto               #   TextService: CRUD + GetDailyText
│   └── score.proto              #   ScoreService: Submit, History, Leaderboard
├── cmd/server/
│   ├── main.go                  # 入口：加载配置 → Wire 注入 → 启动
│   ├── wire.go                  # Wire 注入声明
│   └── wire_gen.go              # Wire 生成代码
├── internal/
│   ├── conf/                    # 配置（conf.proto → conf.pb.go）
│   ├── biz/                     # 业务逻辑层 + Repo 接口
│   │   ├── user.go              #   UserUsecase + JWTConfig
│   │   ├── text.go              #   TextUsecase
│   │   ├── score.go             #   ScoreUsecase
│   │   ├── jwt.go               #   JWT 生成/解析 + 错误定义
│   │   └── *_test.go            #   21 个单元测试
│   ├── data/                    # 数据层（GORM + PostgreSQL）
│   │   ├── data.go              #   Data struct + NewData
│   │   ├── user.go              #   userRepo 实现
│   │   ├── text.go              #   textRepo 实现（含 StringArray）
│   │   └── score.go             #   scoreRepo 实现（含排行榜 SQL）
│   ├── service/                 # 服务层（Proto → Biz）
│   │   ├── auth.go              #   AuthService + 上下文用户提取
│   │   ├── text.go              #   TextService + 管理员权限检查
│   │   ├── score.go             #   ScoreService
│   │   └── errors.go            #   统一错误响应
│   ├── server/                  # 服务器层
│   │   └── http.go               #   HTTP Server + 中间件注册
│   └── pkg/middleware/auth.go   # JWT 认证中间件
├── configs/config.yaml          # 配置文件
├── migrations/001_init.sql      # 数据库 schema + 30 段种子文本
├── third_party/google/api/      # proto 注解依赖
├── go.mod / go.sum              # 依赖（kratos v2.9.2, gorm, jwt, wire）
├── Makefile                     # api/build/run/test/docker 目标
└── Dockerfile                   # 多阶段构建
```

## 核心特性

### go-kratos 框架特性
- **Protobuf API**：3 个 proto 文件定义所有 API，自动生成 Go/HTTP/gRPC 代码
- **Wire DI**：编译时依赖注入，wire_gen.go 手动编写（兼容 wire 工具）
- **Kratos Transport**：使用 kratos v2 的 `transport/http` Server
- **Kratos Config**：protobuf 配置 + YAML 加载
- **Kratos Middleware**：recovery + 自定义 JWTAuth 中间件

### API 端点
| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | /api/v1/auth/register | 用户注册 | - |
| POST | /api/v1/auth/login | 用户登录 | - |
| GET | /api/v1/auth/profile | 获取个人信息 | JWT |
| GET | /api/v1/texts | 文本列表 | - |
| GET | /api/v1/texts/{id} | 获取文本 | - |
| POST | /api/v1/texts | 创建文本 | Admin |
| PUT | /api/v1/texts/{id} | 更新文本 | Admin |
| DELETE | /api/v1/texts/{id} | 删除文本 | Admin |
| GET | /api/v1/texts/daily | 每日推荐 | - |
| POST | /api/v1/scores | 提交成绩 | JWT |
| GET | /api/v1/scores/history | 成绩历史 | JWT |
| GET | /api/v1/scores/leaderboard | 排行榜 | - |

### 数据库
- **PostgreSQL**：users, texts, scores 三表 + 索引
- **GORM**：ORM 操作，连接池管理
- **种子数据**：1 个管理员 + 30 段打字文本（easy/medium/hard 各 10 段）

## 快速启动

```bash
# 1. 启动 PostgreSQL（或使用 Docker）
docker run -d --name pg -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=typemaster -p 5432:5432 postgres

# 2. 初始化数据库
psql -h localhost -U postgres -d typemaster -f migrations/001_init.sql

# 3. 运行后端
cd backend
go run ./cmd/server -conf configs

# 4. 编译 proto（如需修改 API）
make api

# 5. 运行测试
make test

# 6. Docker 构建
make docker
```
