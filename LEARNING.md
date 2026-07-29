# Go Everywhere 学习记录

每个学习阶段对应一个 Pull Request。这里只记录最终实现和验证结果，不记录逐步操作过程。

## 阶段 1：搭建 Gin Web API 基础运行框架

- 日期：2026-07-28 至 2026-07-29
- Pull Request：#2 `feat: add first Gin API and merge test gate`

### 本阶段实现

- 使用 Gin 提供 `GET /health`，返回 `{"status":"ok"}`，并通过 `setupRouter()` 复用正式路由进行 HTTP 测试。
- 使用 `PORT` 配置启动端口，支持 `.env` 本地开发配置，未配置时默认使用 `8080`。
- Makefile 提供环境初始化、依赖安装、本地开发、测试和 Docker 运行命令。
- 使用多阶段 Docker 构建生成非 root、Gin release 模式的最小运行镜像。
- 使用 `docker-compose.local.yaml` 运行和清理本地已构建镜像，模拟部署时的环境变量注入和容器启动方式。
- GitHub Actions 在 Pull Request 和 `main` 推送时执行依赖、格式、静态检查及竞态测试。

### 验证结果

- `make env`、`make install`、`make dev` 和 `make test` 通过。
- `make docker-build`、`make docker-run` 和 `make docker-down` 通过，`/health` 返回 HTTP 200 和预期 JSON。

## 阶段 2：处理查询参数和输入错误

- 日期：2026-07-29
- Pull Request：#3 `feat: learn Gin query parameter validation`

### 本阶段实现

- 新增 `GET /greet?name=Shawn`，使用 `c.Query()` 读取查询参数并返回动态 JSON 问候语。
- 使用标准库清理参数两侧空白；缺少或只包含空白的 `name` 时返回 HTTP 400 和统一 JSON 错误。
- 使用表格驱动测试覆盖有效参数、缺少参数和空白参数，并检查状态码、Content-Type 和 JSON 内容。

### 验证结果

- `go mod tidy` 未产生依赖变更。
- `gofmt`、`go vet ./...` 和 `go test -race ./...` 通过。
