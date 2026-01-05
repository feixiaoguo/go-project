# 用户注册服务

基于 Gin + GORM 实现的用户注册功能。

## 功能特性

- ✅ 用户注册（用户名、手机号、密码）
- ✅ 参数校验（用户名2-16位、手机号11位纯数字、密码6-20位）
- ✅ 业务校验（手机号唯一性）
- ✅ 自动生成唯一用户ID（UUID）
- ✅ MySQL数据持久化
- ✅ Redis缓存（30分钟过期）

## 项目结构

```
.
├── cmd/
│   └── server/
│       └── main.go          # 应用入口
├── internal/
│   ├── config/              # 配置管理
│   │   └── config.go
│   ├── controller/          # 控制器层
│   │   └── user_controller.go
│   ├── database/            # 数据库初始化
│   │   ├── database.go
│   │   └── migrate.go
│   ├── model/               # 数据模型
│   │   └── user.go
│   ├── repository/          # 数据访问层
│   │   └── user_repository.go
│   ├── router/              # 路由配置
│   │   └── router.go
│   └── service/             # 业务逻辑层
│       └── user_service.go
├── sql/
│   └── init.sql             # 数据库初始化SQL
├── go.mod
└── README.md
```

## 快速开始

### 1. 环境要求

- Go 1.21+
- MySQL 5.7+
- Redis 6.0+

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置数据库

创建数据库并执行SQL脚本：

```bash
mysql -u root -p < sql/init.sql
```

或者手动执行 `sql/init.sql` 中的SQL语句。

### 4. 配置环境变量（可选）

默认配置：
- MySQL: localhost:3306, 用户: root, 密码: 123456, 数据库: mydb
- Redis: localhost:6379
- 服务端口: 8080

可通过环境变量覆盖：
```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=mydb
export REDIS_ADDR=localhost:6379
export REDIS_PASSWORD=your_redis_password
export SERVER_PORT=8080
```

### 5. 运行服务

```bash
go run cmd/server/main.go
```

服务将在 `http://localhost:8080` 启动。

## API 接口

### 用户注册

**请求**
```http
POST /api/user/register
Content-Type: application/json

{
  "username": "testuser",
  "phone": "13800138000",
  "password": "123456"
}
```

**响应**
```json
{
  "code": 200,
  "message": "注册成功",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "testuser",
    "phone": "13800138000"
  }
}
```

**错误响应**
```json
{
  "code": 400,
  "message": "手机号已被注册",
  "data": null
}
```

### 健康检查

```http
GET /health
```

## 校验规则

- **用户名**: 2-16位字符，不能为空
- **手机号**: 11位纯数字，不能为空，必须唯一
- **密码**: 6-20位字符，不能为空

## 技术栈

- [Gin](https://github.com/gin-gonic/gin) - Web框架
- [GORM](https://gorm.io/) - ORM框架
- [go-redis](https://github.com/go-redis/redis) - Redis客户端
- [UUID](https://github.com/google/uuid) - UUID生成

## 注意事项

1. 当前版本密码为明文存储，仅用于练手，生产环境请使用加密（如bcrypt）
2. 确保MySQL和Redis服务已启动
3. 首次运行会自动创建数据表结构

