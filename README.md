# Go Everywhere

使用 Go 和 Gin 搭建的 Web API 项目。

## 运行环境

- Go 1.25.1
- Gin 1.12.0
- Make
- Docker
- Docker Compose

## 初始化

```bash
cp .env.example .env
go mod download
```

`.env` 默认配置：

```dotenv
PORT=8080
```

## 本地开发

```bash
make dev
curl http://localhost:8080/health
go test ./...
```

合并前检查：

```bash
go vet ./...
go test -race ./...
```

## Docker

```bash
make docker-build
make docker-run
```

## Docker Compose

```bash
make docker-build
docker compose -f docker-compose.local.yaml up
docker compose -f docker-compose.local.yaml down
```
