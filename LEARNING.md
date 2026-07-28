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

## 阶段 2：建立合并测试门禁

日期：2026-07-28

### 本阶段目标

- 让 GitHub 自动测试每个准备合并到 `main` 的 Pull Request。
- 测试失败或尚未完成时禁止合并。
- 保持测试内容与当前项目规模相匹配。

### 完成的代码和配置

- 增加 `.github/workflows/ci.yml`。
- Pull Request 指向 `main` 或新提交进入 `main` 时运行检查。
- CI 使用 `go.mod` 中的 Go 版本，不单独维护另一份版本号。
- `main` 分支要求名为 `test` 的状态检查成功后才能合并。

### 学到的 GitHub Actions 概念

- Workflow 是 `.github/workflows` 目录中的自动化流程。
- Trigger 决定流程何时运行，本项目监听 `pull_request` 和 `main` 的 `push`。
- Job 是一组在同一运行环境执行的步骤，本项目只有一个名为 `test` 的 Job。
- Step 是 Job 中的单个操作，例如安装 Go、检查格式或运行测试。
- Required status check 是 GitHub 分支保护规则；仅有测试流程还不够，必须把检查设为必需条件才能阻止失败的合并。

### 合并测试执行的检查

```bash
go mod tidy
git diff --exit-code -- go.mod go.sum
gofmt -l <所有受 Git 管理的 Go 文件>
go vet ./...
go test -race ./...
```

### 遇到的问题和解决方法

- GitHub 上曾登记过旧分支的 CI，但它使用 Go 1.26 和已经废弃的目录结构；没有直接复用，而是按当前 Go 1.25.1 单文件项目重新编写。
- GitHub Actions 只负责产生测试结果；另外配置 `main` 分支保护，才能在 `test` 失败或未完成时阻止合并。

### 测试结果

- 本地依赖一致性、格式、`go vet ./...` 和 `go test -race ./...`：通过。
- GitHub Actions Workflow YAML 语法检查：通过。
- GitHub Actions `test`：PR #2 在提交 `3f83a82` 上通过，耗时约 1 分 25 秒。
- `main` 必需状态检查：已启用，要求 `test` 成功且分支基于最新 `main`；管理员不能绕过，禁止强制推送和删除 `main`。

### 下一阶段建议

继续原定学习路线：学习路径参数和 API 路由前缀，增加 `GET /api/v1/hello/:name`，并观察新的 Pull Request 如何自动触发合并测试。

## 阶段 3：使用 Makefile 启动开发服务

日期：2026-07-28

### 本阶段目标

- 使用统一、容易记忆的命令启动本地服务。
- 保持启动过程透明，不引入热重载工具或新依赖。

### 完成的代码和配置

- 新增根目录 `Makefile`。
- 增加 `dev` 目标，执行现有的 `go run .`。
- README 的启动命令改为 `make dev`。

### 学到的 Make 概念

- Makefile 可以给常用命令起一个固定名称。
- `dev` 是一个 Target，执行 `make dev` 时会运行它下面的命令。
- `.PHONY: dev` 表示 `dev` 是命令名称，不是一个需要生成的文件。
- Makefile 中命令行开头必须使用 Tab。

### 使用过的命令

```bash
make dev
curl http://localhost:8080/health
```

### 遇到的问题和解决方法

- 当前阶段只需要简化启动命令，因此没有加入自动重启或文件监听；以后确实需要时再单独学习。
- 使用 `Ctrl+C` 停止服务时，Make 会显示 `Error 1`，因为它执行的 `go run` 进程被手动中断；这是正常的停止方式，不代表启动失败。

### 测试结果

- `make dev`：成功执行 `go run .` 并监听 `:8080`。
- `/health` 冒烟测试：返回 HTTP 200 和 `{"status":"ok"}`。
- 本地依赖一致性、格式、`go vet ./...` 和 `go test -race ./...`：通过。
- GitHub Actions：PR #2 的功能提交 `82c2165` 已通过 `test`；后续文档更新继续由同一门禁复检。

### 下一阶段建议

学习路径参数和 API 路由前缀，增加 `GET /api/v1/hello/:name`，并为它编写测试。

## 阶段 4：使用环境变量配置启动端口

日期：2026-07-28

### 本阶段目标

- 不修改 Go 源码就能更换服务端口。
- 用环境变量文件保存本地开发配置。
- 不把真实环境变量文件提交到 Git。

### 完成的代码和配置

- 新增本地 `.env`，配置 `PORT=8080`。
- 新增可提交的 `.env.example`，告诉其他开发者需要哪些配置。
- 新增 `.gitignore`，忽略真实 `.env`。
- `Makefile` 在执行 `make dev` 前加载并导出 `PORT`。
- `serverAddress()` 从环境变量读取端口，没有配置时默认使用 `8080`。
- 测试覆盖默认端口和自定义端口。

### 学到的环境变量概念

- 环境变量是程序运行时从外部读取的配置，不需要写死在源码中。
- `.env.example` 可以提交，用于说明变量名称和示例值。
- `.env` 属于每个开发环境自己的配置，即使当前只有端口，也默认不提交。
- Makefile 的 `-include .env` 表示存在就加载、不存在也不报错。
- `export PORT` 把 Make 读取到的值传递给 `go run` 启动的程序。
- Go 通过 `os.Getenv("PORT")` 读取环境变量。

### 使用过的命令

```bash
cp .env.example .env
make dev
curl http://localhost:8080/health
```

### 遇到的问题和解决方法

- Go 和 Gin 不会自动读取 `.env`；由 Makefile 负责加载，避免为了一个端口额外引入依赖。
- `.env` 被 Git 忽略，因此新的克隆需要从 `.env.example` 复制一份。

### 测试结果

- 默认端口 `8080`：单元测试通过，本地 `.env` 已恢复为该值。
- 自定义端口：把 `.env` 临时改为 `PORT=18080` 后，`make dev` 监听 `:18080`，`/health` 返回 HTTP 200。
- `.env` 忽略规则：通过 `git check-ignore` 验证。
- 本地依赖一致性、格式、`go vet ./...` 和 `go test -race ./...`：通过。
- GitHub Actions：PR #2 的功能提交 `b2490e8` 已通过 `test`；后续文档更新继续由同一门禁复检。

### 下一阶段建议

学习路径参数和 API 路由前缀，增加 `GET /api/v1/hello/:name`，并为它编写测试。

## 阶段 5：构建可运行的容器镜像

日期：2026-07-29

### 本阶段目标

- 使用一个固定命令构建项目镜像。
- 理解开发时的 `go run .` 和容器中运行编译后二进制文件的区别。
- 保留通过环境变量配置容器启动端口的能力。

### 完成的代码和配置

- 新增 `Dockerfile`，使用 Go 1.25.1 多阶段构建。
- 最终镜像只包含编译后的 `go-everywhere` 二进制文件。
- 新增 `.dockerignore`，排除 Git 数据、本地 `.env` 和 Graphify 产物。
- Makefile 新增 `build-image`，默认构建 `go-everywhere:dev`。
- 可以通过 `IMAGE` 覆盖镜像名称和标签。

### 学到的 Docker 和 Go 概念

- `go build` 会把 Go 源码编译成可直接运行的二进制文件。
- 多阶段构建把编译环境和最终运行环境分开，最终镜像不需要 Go 工具链和源代码。
- `scratch` 是空白基础镜像，适合运行当前不依赖系统文件的静态二进制。
- `CGO_ENABLED=0` 让当前程序构建为不依赖 C 运行库的二进制。
- 镜像通过 `GIN_MODE=release` 让 Gin 使用发布模式，本地 `make dev` 仍保留默认开发模式。
- Kubernetes 或 `docker run -e` 注入的环境变量可以被 `os.Getenv()` 直接读取。
- `EXPOSE 8080` 用于说明镜像的默认监听端口，不会替程序设置 `PORT`。

### 使用过的命令

```bash
make build-image
make build-image IMAGE=example/go-everywhere:1.0.0
docker run --rm -p 9090:9090 -e PORT=9090 go-everywhere:dev
```

### 遇到的问题和解决方法

- 生产镜像不应该通过 `go run .` 在每次启动时重新编译；改为在构建阶段执行 `go build`，运行阶段直接启动二进制。
- 本地 `.env` 不应该复制进镜像；通过 `.dockerignore` 排除，运行时由 Docker 或 Kubernetes 注入环境变量。

### 测试结果

- `make build-image`：成功构建 `go-everywhere:dev`。
- 镜像检查：最终镜像约 13.4 MB，以非 root 用户 `65532:65532` 运行，入口为 `/go-everywhere`。
- 容器端口注入：使用 `PORT=18081` 启动后，程序监听 `:18081`。
- `/health` 容器冒烟测试：返回 HTTP 200 和 `{"status":"ok"}`。
- 本地依赖一致性、格式、`go vet ./...` 和 `go test -race ./...`：通过。

### 下一阶段建议

继续学习路径参数和 API 路由前缀，增加 `GET /api/v1/hello/:name`，并为它编写测试。暂时不加入镜像推送、Kubernetes 清单或部署流程。
