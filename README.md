# Go Everywhere

## Requirements

- [mise](https://mise.jdx.dev/)
- [Docker](https://www.docker.com/)

## Local Development

```shell
make env
make install
make dev
make test
```

## Database Migrations

```shell
make db-up
make migrate
make atlas-diff NAME=describe_schema_change
```

## Endpoints

```shell
curl http://localhost:8080/health
curl "http://localhost:8080/greet?name=Shawn"

curl -c cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"email":"shawn@example.com","password":"password123","nickname":"Shawn"}' \
  http://localhost:8080/users/register

curl -b cookies.txt http://localhost:8080/users/me

curl -b cookies.txt \
  -X PATCH \
  -H "Content-Type: application/json" \
  -H "X-CSRF-Token: <csrf_token>" \
  -d '{"nickname":"New Name"}' \
  http://localhost:8080/users/me
```

## Local Docker Simulation

Infrastructure is defined in `docker-compose.local.yaml`. The separate
`docker-compose.app.yaml` runs the API on the local infrastructure network.

```shell
make docker-build
make docker-run
make docker-down
```
