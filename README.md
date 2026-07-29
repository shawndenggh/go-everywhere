# Go Everywhere

## Requirements

- [mise](https://mise.jdx.dev/)

## Local Development

```shell
make env
make install
make dev
make test
```

## Endpoints

```shell
curl http://localhost:8080/health
curl "http://localhost:8080/greet?name=Shawn"
```

## Local Docker Simulation

```shell
make docker-build
make docker-run
make docker-down
```
