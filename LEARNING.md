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
- 使用 `docker-compose.db.yaml` 运行本地基础设施，使用 `docker-compose.local.yaml` 运行已构建 API 镜像；两个 Compose project 通过共享 Docker network 通信。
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

## 阶段 3：实现持久化用户与 Cookie 会话

- 日期：2026-08-02

### 本阶段实现

- 新增注册、登录、CSRF Token 获取、个人资料查看、昵称修改和当前设备注销接口。
- 使用 bcrypt 保存密码哈希，随机会话与 CSRF Token 只以 SHA-256 哈希写入 PostgreSQL；登录会话有效期为七天并支持多设备独立注销。
- 使用精确 Origin 白名单、凭据 CORS、HttpOnly 会话 Cookie 和会话绑定的双令牌 CSRF 校验保护跨域请求。
- 使用 GORM 访问 PostgreSQL，并由固定版本的 Atlas GORM Provider 根据模型生成和校验版本化迁移；应用启动时不执行 `AutoMigrate`。
- 根目录的 `atlas.hcl` 使用 `local` 环境支持本地开发和 CI，使用 `prod` 环境执行生产迁移；独立的 `db-migration` 镜像复用该配置且不包含 Go 源码或 GORM Provider。
- Compose 提供 PostgreSQL 18.4 应用库和独立 Atlas dev 数据库，Makefile 统一数据库启动、迁移生成、迁移执行、测试和 Docker 运行命令。

### 验证结果

- Atlas 首次迁移、重复应用、迁移状态检查及 GORM 模型同步检查通过。
- `db-migration:dev` 镜像构建成功，并在空 PostgreSQL 数据库完成首次迁移和重复执行无待处理迁移验证。
- `go mod tidy`、`gofmt`、`go vet ./...`、`go test -race ./...`、Compose 配置检查和 `git diff --check` 通过。
- Docker 镜像构建与 Compose 启动通过；真实 HTTP 流程完成注册、资料读取、CSRF 恢复、昵称修改、注销及注销后拒绝访问。
