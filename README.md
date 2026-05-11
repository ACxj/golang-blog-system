# 个人博客系统后端

使用 Go 语言结合 Gin 框架和 GORM 库开发的个人博客系统后端，实现了博客文章的基本管理功能，包括文章的创建、读取、更新和删除（CRUD）操作，同时支持用户认证和评论功能。

## 功能特性

- **用户认证与授权**
  - 用户注册和登录
  - JWT Token 认证
  - 密码加密存储

- **文章管理**
  - 创建文章（需认证）
  - 获取所有文章列表
  - 获取单个文章详情
  - 更新文章（仅作者）
  - 删除文章（仅作者）

- **评论功能**
  - 发表评论（需认证）
  - 获取文章评论列表

- **错误处理与日志记录**
  - 统一的错误处理
  - 请求日志记录

## 技术栈

- **语言**: Go 1.21+
- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite
- **认证**: JWT
- **密码加密**: bcrypt

## 项目结构

```
golang-blog-system/
├── config/
│   ├── config.go        # 应用配置
│   └── database.go      # 数据库配置和连接
├── handlers/
│   ├── auth.go          # 认证相关处理
│   ├── post.go          # 文章相关处理
│   └── comment.go       # 评论相关处理
├── logger/
│   └── logger.go       # 日志记录
├── middleware/
│   └── auth.go          # JWT 认证中间件
├── models/
│   ├── user.go          # 用户模型
│   ├── post.go          # 文章模型
│   └── comment.go       # 评论模型
├── main.go              # 程序入口
├── go.mod               # Go 模块依赖
├── go.sum               # Go 模块校验
├── .env.example         # 环境变量示例
└── .gitignore           # Git 忽略文件
```

## 运行环境

- Go 1.21 或更高版本
- Windows/Linux/macOS

## 安装步骤

1. 克隆或下载项目到本地

2. 进入项目目录
```bash
cd golang-blog-system
```

3. 复制环境变量配置
```bash
cp .env.example .env
```

4. 安装依赖
```bash
go mod download
```

5. 运行项目
```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动

## API 接口文档

### 基础信息

- 基础 URL: `http://localhost:8080/api`
- 认证方式: Bearer Token

### 认证接口

#### 1. 用户注册
- **URL**: `POST /api/auth/register`
- **请求体**:
```json
{
  "username": "testuser",
  "password": "password123",
  "email": "test@example.com"
}
```
- **响应**:
```json
{
  "message": "User registered successfully",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2024-01-01 12:00:00"
  }
}
```

#### 2. 用户登录
- **URL**: `POST /api/auth/login`
- **请求体**:
```json
{
  "username": "testuser",
  "password": "password123"
}
```
- **响应**:
```json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2024-01-01 12:00:00"
  }
}
```

#### 3. 获取用户信息
- **URL**: `GET /api/auth/profile`
- **请求头**: `Authorization: Bearer <token>`
- **响应**:
```json
{
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2024-01-01 12:00:00"
  }
}
```

### 文章接口

#### 1. 获取所有文章
- **URL**: `GET /api/posts`
- **响应**:
```json
{
  "posts": [
    {
      "id": 1,
      "title": "文章标题",
      "content": "文章内容...",
      "user_id": 1,
      "user": {
        "id": 1,
        "username": "testuser",
        "email": "test@example.com",
        "created_at": "2024-01-01 12:00:00"
      },
      "created_at": "2024-01-01 12:00:00",
      "updated_at": "2024-01-01 12:00:00"
    }
  ]
}
```

#### 2. 获取单个文章
- **URL**: `GET /api/posts/:id`
- **响应**:
```json
{
  "post": {
    "id": 1,
    "title": "文章标题",
    "content": "文章内容...",
    "user_id": 1,
    "user": {
      "id": 1,
      "username": "testuser",
      "email": "test@example.com",
      "created_at": "2024-01-01 12:00:00"
    },
    "comments": [...],
    "created_at": "2024-01-01 12:00:00",
    "updated_at": "2024-01-01 12:00:00"
  }
}
```

#### 3. 创建文章
- **URL**: `POST /api/posts`
- **请求头**: `Authorization: Bearer <token>`
- **请求体**:
```json
{
  "title": "文章标题",
  "content": "文章内容..."
}
```
- **响应**:
```json
{
  "message": "Post created successfully",
  "post": {...}
}
```

#### 4. 更新文章
- **URL**: `PUT /api/posts/:id`
- **请求头**: `Authorization: Bearer <token>`
- **请求体**:
```json
{
  "title": "新标题",
  "content": "新内容..."
}
```
- **响应**:
```json
{
  "message": "Post updated successfully",
  "post": {...}
}
```

#### 5. 删除文章
- **URL**: `DELETE /api/posts/:id`
- **请求头**: `Authorization: Bearer <token>`
- **响应**:
```json
{
  "message": "Post deleted successfully"
}
```

### 评论接口

#### 1. 获取文章评论
- **URL**: `GET /api/comments?post_id=1`
- **响应**:
```json
{
  "comments": [
    {
      "id": 1,
      "content": "评论内容",
      "user_id": 1,
      "user": {
        "id": 1,
        "username": "testuser",
        "email": "test@example.com",
        "created_at": "2024-01-01 12:00:00"
      },
      "post_id": 1,
      "created_at": "2024-01-01 12:00:00"
    }
  ]
}
```

#### 2. 发表评论
- **URL**: `POST /api/comments?post_id=1`
- **请求头**: `Authorization: Bearer <token>`
- **请求体**:
```json
{
  "content": "评论内容"
}
```
- **响应**:
```json
{
  "message": "Comment created successfully",
  "comment": {...}
}
```

### 健康检查

- **URL**: `GET /health`
- **响应**:
```json
{
  "status": "ok",
  "time": "2024-01-01 12:00:00"
}
```

## 测试用例

### 使用 curl 测试

1. **注册**:
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123","email":"test@example.com"}'
```

2. **登录**:
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```

3. **创建文章**:
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"title":"测试文章","content":"这是文章内容"}'
```

4. **获取文章列表**:
```bash
curl http://localhost:8080/api/posts
```

5. **发表评论**:
```bash
curl -X POST http://localhost:8080/api/posts/1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"content":"这是一条评论"}'
```

## 注意事项

1. 首次运行会自动创建 SQLite 数据库文件 `blog.db`
2. JWT Token 有效期为 24 小时
3. 生产环境请修改 `middleware/auth.go` 中的 `jwtSecret`
4. 密码使用 bcrypt 加密存储

## 许可证

MIT License
