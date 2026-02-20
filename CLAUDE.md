# LifeTrack Server 项目指南

## 项目概述

LifeTrack Server 是 LifeTrack iOS 应用的后端服务，提供 RESTful API。

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite (开发) / PostgreSQL (生产)
- **认证**: JWT
- **分词**: gojieba (中文分词，用于日记搜索)

## 项目结构

```
lifetrack-server/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口和路由配置
├── internal/
│   ├── config/
│   │   └── config.go            # 配置管理
│   ├── handler/                 # HTTP Handler 层
│   │   ├── auth_handler.go      # 认证相关
│   │   ├── checkin_handler.go   # 打卡相关
│   │   ├── diary_handler.go     # 日记相关
│   │   ├── plan_handler.go      # 计划相关
│   │   └── quicknote_handler.go # 快速笔记
│   ├── middleware/
│   │   ├── auth.go              # JWT 认证中间件
│   │   └── cors.go              # CORS 中间件
│   ├── model/                   # 数据模型
│   │   ├── checkin.go
│   │   ├── diary.go
│   │   ├── plan.go
│   │   ├── quicknote.go
│   │   ├── response.go          # 统一响应格式
│   │   └── user.go
│   ├── repository/              # 数据访问层
│   │   ├── checkin_repo.go
│   │   ├── diary_repo.go
│   │   ├── plan_repo.go
│   │   ├── quicknote_repo.go
│   │   └── user_repo.go
│   └── service/                 # 业务逻辑层
│       ├── auth_service.go
│       ├── checkin_service.go
│       ├── diary_service.go
│       ├── plan_service.go
│       └── quicknote_service.go
├── uploads/                     # 上传文件存储目录
│   ├── checkin/                 # 打卡图片
│   └── diary/                   # 日记图片
├── config.yaml                  # 配置文件
└── go.mod
```

## API 路由

### 认证 (无需 Token)
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录

### 打卡 (需要 Token)
- `GET /api/v1/checkin/items` - 获取打卡项列表
- `POST /api/v1/checkin/items` - 创建打卡项
- `PUT /api/v1/checkin/items/:id` - 更新打卡项
- `DELETE /api/v1/checkin/items/:id` - 删除打卡项
- `GET /api/v1/checkin/items/:id/calendar` - 获取日历数据
- `GET /api/v1/checkin/items/:id/statistics` - 获取详细统计
- `GET /api/v1/checkin/records` - 获取打卡记录
- `POST /api/v1/checkin/records` - 创建打卡记录
- `DELETE /api/v1/checkin/records/:id` - 删除打卡记录
- `GET /api/v1/checkin/statistics` - 获取统计概览
- `GET /api/v1/checkin/statistics/overall` - 获取综合统计
- `POST /api/v1/checkin/upload` - 上传打卡图片

### 日记 (需要 Token)
- `GET /api/v1/diary` - 获取日记列表
- `GET /api/v1/diary/search` - 搜索日记
- `GET /api/v1/diary/:id` - 获取日记详情
- `POST /api/v1/diary` - 创建日记
- `PUT /api/v1/diary/:id` - 更新日记
- `DELETE /api/v1/diary/:id` - 删除日记
- `POST /api/v1/diary/:id/images` - 上传日记图片
- `DELETE /api/v1/diary/:id/images/:imageId` - 删除日记图片

### 计划 (需要 Token)
- `GET /api/v1/plans` - 获取计划列表
- `POST /api/v1/plans` - 创建计划
- `PUT /api/v1/plans/:id` - 更新计划
- `DELETE /api/v1/plans/:id` - 删除计划
- `POST /api/v1/plans/:id/tasks` - 添加任务
- `PUT /api/v1/tasks/:id` - 更新任务
- `DELETE /api/v1/tasks/:id` - 删除任务

### 快速笔记 (需要 Token)
- `GET /api/v1/quicknotes` - 获取笔记列表
- `POST /api/v1/quicknotes` - 创建笔记
- `PUT /api/v1/quicknotes/:id` - 更新笔记
- `DELETE /api/v1/quicknotes/:id` - 删除笔记

## 数据模型

### CheckInItem (打卡项)
```go
type CheckInItem struct {
    ID            uint64     `gorm:"primaryKey"`
    UserID        uint64     `gorm:"not null;index"`
    Name          string     `gorm:"type:varchar(100);not null"`
    ScheduledTime *string    `gorm:"type:varchar(10)"`       // HH:mm
    Icon          *string    `gorm:"type:varchar(50)"`
    Color         *string    `gorm:"type:varchar(20)"`
    Remind        bool       `gorm:"default:false"`
    RepeatType    int        `gorm:"default:0"`              // 0=每天,1=工作日,2=周末,3=自定义,4=间隔,5=自由
    RepeatDays    *string    `gorm:"type:varchar(50)"`       // 自定义时的星期，如 "1,3,5"
    IntervalDays  int        `gorm:"default:1"`              // 间隔天数
    CheckType     *int       `gorm:"default:0"`              // 0=普通,1=图片,2=数值
    ValueUnit     *string    `gorm:"type:varchar(20)"`       // 数值单位
    IsActive      bool       `gorm:"default:true"`
}
```

### CheckInRecord (打卡记录)
```go
type CheckInRecord struct {
    ID        uint64    `gorm:"primaryKey"`
    ItemID    uint64    `gorm:"not null;index"`
    UserID    uint64    `gorm:"not null;index"`
    CheckDate string    `gorm:"type:varchar(10);not null"`  // yyyy-MM-dd
    CheckedAt time.Time `gorm:"autoCreateTime"`
    Note      *string   `gorm:"type:text"`
    ImageURL  *string   `gorm:"type:varchar(500)"`          // 图片打卡
    Value     *float64  `gorm:"type:decimal(10,2)"`         // 数值打卡
}
```

## 统一响应格式

```go
type Response struct {
    Code    int         `json:"code"`    // 0=成功, 非0=错误
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}
```

## 已知问题和待优化

### 高优先级
1. **打卡重复检查竞态条件**: 并发请求可能创建重复记录，需添加数据库唯一约束
2. **UserID 获取方式不一致**: 部分 handler 使用 `middleware.GetUserID(c)`，部分使用 `c.GetUint64("userID")`
3. **缺乏数据库事务**: 删除操作涉及多表但没有事务保护

### 中优先级
1. **N+1 查询问题**: GetStatistics 中循环查询每个打卡项的记录
2. **错误码不一致**: 部分使用 HTTP 状态码，部分使用自定义错误码
3. **日志系统缺失**: 当前使用 println 调试

### 低优先级
1. 手工排序算法应改用标准库
2. 添加请求日志中间件
3. 添加单元测试

## 常用命令

### 运行服务
```bash
cd /Users/bytedance/go/src/github.com/xujingshi/lifetrack-server
go run cmd/server/main.go
```

### 测试 API
```bash
# 登录获取 token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456"}'

# 使用 token 访问 API
curl http://localhost:8080/api/v1/checkin/items \
  -H "Authorization: Bearer <token>"
```

## 配置说明

配置文件 `config.yaml`:
```yaml
server:
  port: 8080
  mode: debug  # debug/release

database:
  driver: sqlite
  dsn: ./lifetrack.db

jwt:
  secret: your-secret-key
  expire: 168h  # 7 days

upload:
  path: ./uploads
  max_size: 10485760  # 10MB
```

## 开发注意事项

1. 所有需要认证的接口都要经过 `middleware.JWTAuth()` 中间件
2. 从 Context 获取用户 ID 统一使用 `middleware.GetUserID(c)`
3. 日期字符串格式统一为 `yyyy-MM-dd`
4. 文件上传需检查类型和大小限制
5. 删除记录时注意清理关联的文件

## 生产环境部署

### 服务器信息

- **服务器**: 101.201.102.33 (别名: goruyi)
- **域名**: http://ruvision.cn/lifetrack
- **SSH**: `ssh root@101.201.102.33` 或 `goruyi`

### 部署目录

```
/opt/lifetrack/
├── lifetrack-server      # 可执行文件
├── lifetrack.db          # SQLite 数据库
└── uploads/              # 上传文件目录
    ├── avatar/           # 用户头像
    ├── checkin/          # 打卡图片
    └── diary/            # 日记图片
```

### Systemd 服务

服务配置文件: `/etc/systemd/system/lifetrack.service`

```ini
[Unit]
Description=LifeTrack Server
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/lifetrack
Environment=SERVER_PORT=8081
Environment=GIN_MODE=release
Environment=JWT_SECRET=<your-secret>
ExecStart=/opt/lifetrack/lifetrack-server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### Nginx 配置

配置文件: `/etc/nginx/locations/lifetrack-location.conf`

```nginx
location /lifetrack/ {
    rewrite ^/lifetrack(/.*)$ $1 break;
    proxy_pass http://127.0.0.1:8081;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

在 `/etc/nginx/conf.d/ruyi.conf` 的 server 块中 include:
```nginx
include /etc/nginx/locations/lifetrack-location.conf;
```

### 常用运维命令

```bash
# SSH 登录服务器
goruyi  # 或 ssh root@101.201.102.33

# 服务管理
systemctl start lifetrack     # 启动服务
systemctl stop lifetrack      # 停止服务
systemctl restart lifetrack   # 重启服务
systemctl status lifetrack    # 查看状态
journalctl -u lifetrack -f    # 查看实时日志

# Nginx 管理
nginx -t                      # 测试配置
systemctl reload nginx        # 重载配置

# 更新部署
cd /opt/lifetrack
systemctl stop lifetrack
# 上传新的 lifetrack-server 可执行文件
systemctl start lifetrack
```

### 部署新版本

由于项目依赖 gojieba (CGO)，需要在服务器上编译:

```bash
# 本地: 上传源码到服务器
scp -r /Users/bytedance/go/src/github.com/xujingshi/lifetrack-server root@101.201.102.33:/tmp/

# 服务器: 编译并部署
ssh root@101.201.102.33
cd /tmp/lifetrack-server
go build -o lifetrack-server ./cmd/server/
systemctl stop lifetrack
cp lifetrack-server /opt/lifetrack/
systemctl start lifetrack
```

### 环境变量

| 变量 | 说明 | 默认值 |
|-----|------|-------|
| SERVER_PORT | 服务监听端口 | 8080 |
| GIN_MODE | Gin 运行模式 | debug |
| JWT_SECRET | JWT 签名密钥 | (必填) |
| JWT_EXPIRE_HOUR | Token 过期时间(小时) | 168 |
| UPLOAD_PATH | 上传文件路径 | ./uploads |
| UPLOAD_MAX_SIZE | 上传大小限制(MB) | 10 |

### API 访问地址

- **生产环境**: http://ruvision.cn/lifetrack/api/v1
- **本地开发**: http://localhost:8080/api/v1
