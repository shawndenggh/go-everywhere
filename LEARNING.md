# Go Everywhere 学习记录

这个文件记录项目每个阶段的目标、实现和下一步。开始新的学习会话时，请先阅读本文件、`README.md` 和最近的 Git 提交。

## 阶段 1：用 Gin 跑通第一个 API

日期：2026-07-28

### 本阶段目标

- 认识 Go 程序的入口函数。
- 使用 Gin 创建 HTTP 路由。
- 返回一个 JSON 响应。
- 使用 Go 自带的 HTTP 测试工具验证接口。

### 完成的代码

- 在 `main.go` 中通过 `gin.Default()` 创建路由引擎。
- 提取 `setupRouter()`，让启动程序和测试复用同一个路由。
- 增加 `GET /health`，成功时返回 `{"status":"ok"}`。
- 在 `main_test.go` 中验证状态码、Content-Type 和 JSON 内容。

### 学到的 Go 和 Gin 概念

- `package main` 表示这个包可以编译成可执行程序。
- `main()` 是程序的入口函数。
- 函数可以返回一个值，例如 `setupRouter()` 返回 `*gin.Engine`。
- `router.GET()` 把 HTTP GET 方法和 URL 路径绑定到处理函数。
- `gin.Context` 包含一次 HTTP 请求和响应所需的信息。
- `c.JSON()` 用指定的 HTTP 状态码返回 JSON。
- `httptest` 可以在不真正占用端口的情况下测试 HTTP 路由。

### 使用过的命令

```bash
go mod tidy
go run .
curl http://localhost:8080/health
go test ./...
```

### 遇到的问题和解决方法

- Gin 依赖多个间接依赖；使用 `go mod tidy` 自动下载依赖并生成 `go.sum`。
- 原来的程序只打印 `Hello, World!`；将入口改为启动 Gin 路由，同时保留单一文件结构，避免过早分层。

### 测试结果

- `go test ./...`：通过。
- `go vet ./...`：通过。
- `/health` 冒烟测试：真实启动服务后返回 HTTP 200 和 `{"status":"ok"}`。

### 下一阶段建议

学习路径参数和 API 路由前缀，增加一个简单的 `GET /api/v1/hello/:name` 接口，并为它编写测试。暂时不要引入数据库或复杂的目录结构。
