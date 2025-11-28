# QAsys - 智能问答系统

基于 Go Kratos 框架的智能问答系统 MVP 版本。

## 技术栈

- **框架**: Go Kratos v2
- **存储**: 内存存储（后期可替换为 MySQL/PostgreSQL）
- **协议**: HTTP + gRPC

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 运行项目

```bash
# 方式一：使用 go run
go run ./cmd/qasys -conf ./configs

# 方式二：使用 make
make run

# 方式三：编译后运行
make build
./bin/qasys -conf ./configs
```

### 3. 服务端口

- HTTP: `http://localhost:8000`
- gRPC: `localhost:9000`

## API 接口

### 健康检查

```bash
curl http://localhost:8000/health
```

### 创建问题

```bash
curl -X POST http://localhost:8000/api/v1/questions \
  -H "Content-Type: application/json" \
  -d '{"content": "你好"}'
```

### 获取问题列表

```bash
curl http://localhost:8000/api/v1/questions?page=1&page_size=10
```

### 获取问题详情

```bash
curl http://localhost:8000/api/v1/questions/1
```

### 生成答案

```bash
curl -X POST http://localhost:8000/api/v1/questions/1/answer
```

### 删除问题

```bash
curl -X DELETE http://localhost:8000/api/v1/questions/1
```

## 项目结构

```
QAsys/
├── api/                    # API 定义（后期添加 protobuf）
├── cmd/qasys/              # 应用入口
│   ├── main.go             # 主函数
│   ├── wire.go             # Wire 依赖注入定义
│   └── wire_gen.go         # Wire 生成代码
├── configs/                # 配置文件
│   └── config.yaml
├── internal/
│   ├── biz/                # 业务逻辑层
│   │   ├── biz.go
│   │   └── qa.go
│   ├── conf/               # 配置结构
│   │   └── conf.go
│   ├── data/               # 数据层
│   │   ├── data.go
│   │   └── qa.go
│   ├── server/             # HTTP/gRPC 服务器
│   │   ├── grpc.go
│   │   ├── http.go
│   │   └── server.go
│   └── service/            # 服务层
│       ├── qa.go
│       └── service.go
├── go.mod
├── Makefile
└── README.md
```

## 后期扩展

1. **数据库**: 替换内存存储为 MySQL/PostgreSQL
2. **缓存**: 添加 Redis 缓存
3. **AI 问答**: 接入 OpenAI/Claude API
4. **认证**: 添加 JWT 认证
5. **限流**: 添加请求限流
6. **日志**: 接入 ELK 日志系统
7. **监控**: 添加 Prometheus 监控

## License

MIT
