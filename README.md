# Go Web Service Scaffold

一个通用的 Go Web 服务脚手架，提供开箱即用的基础设施组件，针对于小型项目，可用于快速构建Go开发项目。

## 特性

- 分层架构（Handler → Service → Model）
- YAML 配置管理，支持环境变量覆盖
- 结构化日志
- HTTP 路由（httprouter）+ 中间件链
- 数据库 ORM（GORM v2，支持 MySQL）
- WebSocket 连接管理
- HTTP 客户端封装（重试、超时、连接池）
- 统一响应格式与错误码体系
- AES 加解密工具
- 定时任务调度
- Docker 多阶段构建
- Makefile 构建工具

## 快速开始

### 1. 配置

复制并修改配置文件：

```bash
cp configs/config.yaml configs/config.local.yaml
# 编辑 config.local.yaml 填入实际配置
```

### 2. 运行

```bash
# 直接运行
make run

# 或指定配置文件
go run ./cmd/server/ ./configs/config.local.yaml

# 或使用环境变量
CONFIG_PATH=./configs/config.local.yaml go run ./cmd/server/
```

### 3. 编译

```bash
make build
# 输出: bin/server
```

### 4. Docker

```bash
make docker
docker run -p 8080:8080 server:dev
```

## 项目结构

```
├── cmd/server/          # 程序入口
├── configs/             # 配置文件
├── internal/            # 内部包（不对外暴露）
│   ├── app/             # 应用生命周期管理
│   ├── config/          # 配置结构定义
│   ├── handler/         # HTTP 处理器
│   ├── middleware/      # 中间件
│   ├── model/           # 数据库模型与操作
│   ├── router/          # 路由注册
│   ├── service/         # 业务逻辑
│   └── websocket/       # WebSocket 管理
├── pkg/                 # 可复用公共包
│   ├── httpclient/      # HTTP 客户端
│   ├── logger/          # 日志
│   ├── response/        # 统一响应
│   ├── crypto/          # 加解密
│   └── cron/            # 定时任务
├── scripts/             # 构建与部署脚本
├── Makefile             # 构建命令
└── README.md
```

## 开发指南

### 添加新的 API 模块

1. 在 `internal/handler/` 下创建处理器文件
2. 在 `internal/service/` 下创建业务逻辑
3. 在 `internal/model/` 下创建数据模型
4. 在 `internal/router/router.go` 中注册路由

### 添加中间件

在 `internal/middleware/` 下创建中间件函数，然后在路由注册时应用。

### WebSocket 消息处理

设置 `Manager.MessageHandler` 回调函数来处理收到的消息：

```go
app.WSManager.MessageHandler = func(conn *websocket.Connection, msg []byte) {
    // 解析消息并分发到对应处理函数
}
```

## 配置说明

所有配置项见 `configs/config.yaml`，支持以下方式覆盖：

1. 修改 YAML 文件
2. 设置 `CONFIG_PATH` 环境变量指定不同配置文件
3. 命令行参数传入配置文件路径

## 技术选型理由

| 组件 | 选型 | 理由 |
|------|------|------|
| 路由 | httprouter | 零内存分配，性能优异 |
| ORM | GORM v2 | 社区活跃，功能完善 |
| 日志 | zap | 高性能结构化日志 |
| WebSocket | gorilla/websocket | 成熟稳定，功能完整 |
| 配置 | yaml.v3 | 可读性好，支持复杂结构 |
