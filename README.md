# LifeTrack Server

自律打卡 & 日记 App 的 Go 后端服务。

## 技术栈

- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL
- **认证**: JWT
- **中文分词**: go-jieba

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置数据库

创建 MySQL 数据库：

```sql
CREATE DATABASE lifetrack CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. 设置环境变量

```bash
export DB_HOST=127.0.0.1
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=lifetrack
export JWT_SECRET=your-secret-key
export SERVER_PORT=8080
```

或者直接使用默认配置（适用于本地开发）。

### 4. 运行服务

```bash
go run cmd/server/main.go
```

服务将启动在 http://localhost:8080

## API 文档

### 认证

| Method | Path | 描述 |
|--------|------|------|
| POST | /api/v1/auth/register | 用户注册 |
| POST | /api/v1/auth/login | 用户登录 |
| POST | /api/v1/auth/refresh | 刷新 Token |

### 规划

| Method | Path | 描述 |
|--------|------|------|
| GET | /api/v1/plans | 获取规划列表 |
| POST | /api/v1/plans | 创建规划 |
| PUT | /api/v1/plans/:id | 更新规划 |
| DELETE | /api/v1/plans/:id | 删除规划 |
| PATCH | /api/v1/plans/:id/status | 更新状态 |

### 打卡

| Method | Path | 描述 |
|--------|------|------|
| GET | /api/v1/checkin/items | 获取打卡项列表 |
| POST | /api/v1/checkin/items | 创建打卡项 |
| PUT | /api/v1/checkin/items/:id | 更新打卡项 |
| DELETE | /api/v1/checkin/items/:id | 删除打卡项 |
| GET | /api/v1/checkin/items/:id/calendar | 获取日历数据 |
| GET | /api/v1/checkin/records | 获取打卡记录 |
| POST | /api/v1/checkin/records | 打卡 |
| DELETE | /api/v1/checkin/records/:id | 取消打卡 |
| GET | /api/v1/checkin/statistics | 获取统计数据 |

### 日记

| Method | Path | 描述 |
|--------|------|------|
| GET | /api/v1/diaries | 获取日记列表 |
| POST | /api/v1/diaries | 创建日记 |
| GET | /api/v1/diaries/:id | 获取日记详情 |
| PUT | /api/v1/diaries/:id | 更新日记 |
| DELETE | /api/v1/diaries/:id | 删除日记 |
| GET | /api/v1/diaries/search | 搜索日记 |
| POST | /api/v1/diaries/:id/images | 上传图片 |
| DELETE | /api/v1/diaries/:id/images/:imageId | 删除图片 |

## 项目结构

```
lifetrack-server/
├── cmd/
│   └── server/
│       └── main.go          # 主入口
├── internal/
│   ├── config/              # 配置管理
│   ├── handler/             # HTTP 处理器
│   ├── middleware/          # 中间件
│   ├── model/               # 数据模型
│   ├── repository/          # 数据访问层
│   └── service/             # 业务逻辑层
├── uploads/                 # 图片上传目录
├── go.mod
└── go.sum
```

## 请求示例

### 注册

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"123456"}'
```

### 登录

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}'
```

### 创建打卡项

```bash
curl -X POST http://localhost:8080/api/v1/checkin/items \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"name":"早起","scheduled_time":"06:00","repeat_type":0,"remind":true}'
```

### 打卡

```bash
curl -X POST http://localhost:8080/api/v1/checkin/records \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"item_id":1,"check_date":"2024-01-15"}'
```
