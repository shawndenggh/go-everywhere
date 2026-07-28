# Go Everywhere

> Build web systems that run everywhere.

Go Everywhere 是一个通过逐步学习 Go 和 Gin 搭建起来的 Web API 项目。每个学习阶段对应一个 Pull Request，并通过测试和简洁的阶段总结记录演进过程。

## 当前阶段

阶段 1：搭建 Gin Web API 基础运行框架（PR #2）。

当前包含最小的 HTTP 服务、路由测试、合并测试门禁和镜像构建能力，还没有引入配置系统、目录分层、数据库、认证或 Kubernetes 配置。

## 环境要求

- Go 1.25.1
- Gin 1.12.0

仓库使用 [mise](https://mise.jdx.dev/) 固定 Go 版本。已经安装 Go 1.25.1 时，也可以直接使用 `go` 命令。

## 安装依赖

```bash
go mod tidy
```

这条命令会下载 `go.mod` 中声明的依赖，并生成或更新 `go.sum`。

## 配置环境变量

仓库提供 `.env.example` 作为配置模板，真实的 `.env` 不会提交到 Git：

```bash
cp .env.example .env
```

当前配置只有启动端口：

```dotenv
PORT=8080
```

修改 `.env` 中的 `PORT` 后重新执行 `make dev`，服务就会监听新端口。如果没有配置 `PORT`，程序默认使用 `8080`。

## 启动服务

```bash
make dev
```

`make dev` 会先从 `.env` 加载 `PORT`，再执行 `go run .`。默认访问地址为 `http://localhost:8080`。

## 构建镜像

```bash
make docker-build
```

默认生成名为 `go-everywhere:dev` 的本地镜像。需要自定义镜像名或标签时，可以覆盖 `IMAGE`：

```bash
make docker-build IMAGE=example/go-everywhere:1.0.0
```

镜像使用多阶段构建：第一阶段编译 Go 程序，最终镜像只包含编译后的二进制文件，不会在容器启动时执行 `go run .`。容器中的 Gin 默认使用 `release` 模式。

可以通过容器环境变量指定启动端口：

```bash
docker run --rm -p 9090:9090 -e PORT=9090 go-everywhere:dev
```

## 运行镜像

先使用 `make docker-build` 构建镜像，然后运行：

```bash
make docker-run
```

`docker-run` 会读取 `.env` 中的 `PORT`，把相同端口注入容器并映射到本机。没有 `.env` 或没有配置 `PORT` 时使用 `8080`。使用 `Ctrl+C` 停止后，Docker 会自动删除已经停止的容器。

也可以临时覆盖端口或镜像：

```bash
make docker-run PORT=9090 IMAGE=example/go-everywhere:1.0.0
```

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

## 合并测试

GitHub Actions 会在以下情况自动运行 `.github/workflows/ci.yml`：

- 有 Pull Request 准备合并到 `main`。
- 有新提交进入 `main`。

合并测试依次检查：

1. `go.mod` 和 `go.sum` 是否与源码依赖一致。
2. 所有 Go 文件是否已经使用 `gofmt` 格式化。
3. `go vet ./...` 静态检查是否通过。
4. `go test -race ./...` 测试和并发竞争检查是否通过。

GitHub 仓库把名为 `test` 的检查设置为 `main` 的必需状态。该检查失败或尚未完成时，Pull Request 不能合并。

## 代码入口

- `.env.example`：记录项目支持的环境变量及默认示例。
- `Makefile`：加载 `.env`，提供 `make dev`、`make docker-build` 和 `make docker-run`。
- `Dockerfile`：编译 Go 二进制并生成最小运行镜像。
- `.dockerignore`：防止本地 `.env` 和无关文件进入镜像构建上下文。
- `main()`：创建路由并根据 `PORT` 启动服务。
- `serverAddress()`：读取 `PORT`，没有配置时使用 `8080`。
- `setupRouter()`：注册所有 HTTP 路由。
- `GET /health`：返回服务当前是否可以响应请求。

## 如何继续学习

学习过程记录在 [LEARNING.md](LEARNING.md)。开始新会话时，可以让 AI 先阅读 `AGENTS.md`、`README.md`、`LEARNING.md` 和最近的 Git 提交，再由你指定本次要学习的内容；如果暂时没有想法，再让 AI 提供建议。
