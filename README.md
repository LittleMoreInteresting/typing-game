# TypeMaster - 英文打字游戏

一个全栈英文打字练习平台，支持用户注册登录、打字练习、成绩统计、排行榜和每日挑战。

## 技术栈

| 层 | 技术 |
|---|------|
| **前端** | Nuxt 3 + Element Plus + Tailwind CSS + Pinia |
| **后端** | Go Kratos v2 + Wire DI + Protobuf API |
| **数据库** | PostgreSQL 15 |
| **认证** | JWT (golang-jwt/v5) |
| **ORM** | GORM |

## 功能

- **用户系统**：注册、登录、JWT 认证、个人资料
- **打字练习**：实时 WPM/准确率统计、错误高亮、倒计时
- **文本管理**：管理员 CRUD 文本素材，支持难度分级
- **成绩记录**：每次练习自动提交成绩，历史记录可查
- **排行榜**：全站 WPM 排行榜
- **每日挑战**：每日推荐文本

## 项目结构

```
typing-game/
├── backend/                  # Go Kratos 后端
│   ├── api/typemaster/v1/    # Protobuf API 定义 (auth/text/score)
│   ├── cmd/server/           # 入口 + Wire 依赖注入
│   ├── internal/
│   │   ├── biz/              # 业务逻辑 + Repo 接口
│   │   ├── data/             # GORM 数据层实现
│   │   ├── service/          # Proto ↔ Biz 转换层
│   │   ├── server/           # HTTP 服务 + 中间件
│   │   ├── conf/             # Kratos 配置 proto
│   │   └── pkg/middleware/   # JWT 认证中间件
│   ├── configs/config.yaml   # 运行配置
│   ├── migrations/           # SQL 迁移脚本 (含种子数据)
│   └── Makefile
├── frontend/                 # Nuxt 3 前端
│   ├── pages/                # 7 个页面
│   ├── components/           # 4 个组件
│   ├── stores/               # Pinia (auth + game)
│   └── assets/css/           # 全局样式
├── docs/                     # PRD + 架构文档
├── typing-game/              # 原始单文件 HTML 版本
└── docker-compose.yml
```

## 快速开始 (Docker)

```bash
# 一键启动 PostgreSQL + 后端 + 前端
docker-compose up -d
```

服务地址：
- 前端：http://localhost:3000
- 后端 API：http://localhost:8000/api/v1
- PostgreSQL：localhost:5432

> **安全提示**：`docker-compose.yml` 中的 `JWT_SECRET` 只是开发默认值，正式部署请通过环境变量覆盖：`JWT_SECRET=<随机长字符串> docker-compose up -d`。种子数据自带的 `admin/admin123` 可在启动时用 `ADMIN_PASSWORD=<新密码>` 重置。

## 本地开发

### 前置条件

- Go 1.25+
- Node.js 18+
- PostgreSQL 15+ (或通过 `docker-compose up -d postgres` 启动)

### 后端

```bash
cd backend

# 1. 安装依赖
go mod tidy

# 2. 确保数据库已运行，执行迁移
psql -h localhost -U postgres -d typemaster -f migrations/001_init.sql

# 3. 设置 JWT 密钥并运行（JWT_SECRET 环境变量优先于配置文件）
JWT_SECRET=dev-secret go run ./cmd/server -conf configs

# 后端启动在 :8000
```

### 前端

```bash
cd frontend

# 1. 安装依赖
npm install

# 2. 启动开发服务器
npm run dev

# 前端启动在 :3000
```

### 默认账号

数据库种子数据包含一个管理员账号：
- 用户名：`admin`
- 密码：`admin123`

> ⚠️ 仅供本地开发。部署时请通过 `ADMIN_PASSWORD` 环境变量在启动时重置该密码。

### 环境变量

后端支持以下环境变量（优先级高于 `config.yaml`）：

| 变量 | 说明 |
|------|------|
| `DB_SOURCE` | PostgreSQL 连接串 |
| `JWT_SECRET` | JWT 签名密钥（生产必填，缺失且配置为空时服务拒绝启动） |
| `ADMIN_PASSWORD` | 设置后启动时重置 admin 密码 |

## API 端点

### Auth

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/register` | 注册 |
| POST | `/api/v1/auth/login` | 登录 |
| GET | `/api/v1/auth/profile` | 获取当前用户信息 |

### Text

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/texts` | 文本列表 |
| GET | `/api/v1/texts/{id}` | 获取单个文本 |
| POST | `/api/v1/texts` | 创建文本（管理员） |
| PUT | `/api/v1/texts/{id}` | 更新文本（管理员） |
| DELETE | `/api/v1/texts/{id}` | 删除文本（管理员） |
| GET | `/api/v1/texts/daily` | 每日推荐文本 |

### Score

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/scores` | 提交成绩 |
| GET | `/api/v1/scores/history` | 成绩历史 |
| GET | `/api/v1/scores/leaderboard` | 排行榜 |

## 测试

```bash
cd backend
go test ./internal/biz/... -v    # 21 个单元测试
```

## 重新编译 Protobuf

如果修改了 `.proto` 文件，需要重新编译：

```bash
cd backend
make api
```

## 配置说明

后端配置文件 `backend/configs/config.yaml`：

```yaml
bootstrap:
  server:
    addr: "0.0.0.0:8000"
    timeout: 30
  data:
    driver: postgres
    source: "host=localhost port=5432 user=postgres password=postgres dbname=typemaster sslmode=disable"
  auth:
    jwt_secret: ""           # 建议用 JWT_SECRET 环境变量注入
    expire_hours: 24
```

## License

MIT
