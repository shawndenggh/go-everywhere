# Go Everywhere

> Build web systems that run everywhere.

Go Everywhere 是一个通过逐步学习 Go 和 Gin 搭建起来的 Web API 项目。每个阶段只增加一个容易理解的能力，并通过测试和 Git 提交记录演进过程。

## 当前阶段

阶段 1：使用 Gin 提供第一个健康检查接口。

当前只有最小的 HTTP 服务和路由测试，还没有引入配置系统、目录分层、数据库、认证、Docker 或 CI。

## 环境要求

- Go 1.25.1
- Gin 1.12.0

仓库使用 [mise](https://mise.jdx.dev/) 固定 Go 版本。已经安装 Go 1.25.1 时，也可以直接使用 `go` 命令。

## 安装依赖

```bash
go mod tidy
```

这条命令会下载 `go.mod` 中声明的依赖，并生成或更新 `go.sum`。

## 启动服务

```bash
go run .
```

服务启动后监听 `http://localhost:8080`。

## 访问 API

```bash
curl http://localhost:8080/health
```

预期响应：

```json
{"status":"ok"}
```

## 运行测试

```bash
go test ./...
```

测试通过 `setupRouter()` 获得与正式程序相同的路由，并使用 `httptest` 在内存中请求 `/health`，不需要先启动真实服务。

## 代码入口

- `main()`：创建路由并在 `:8080` 启动服务。
- `setupRouter()`：注册所有 HTTP 路由。
- `GET /health`：返回服务当前是否可以响应请求。

## 如何继续学习

学习过程记录在 [LEARNING.md](LEARNING.md)。开始新会话时，可以让 AI 先阅读 `AGENTS.md`、`README.md`、`LEARNING.md` 和最近的 Git 提交，再根据“下一阶段建议”继续。
