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

`make env` copies the local defaults from `.env.example`. Database commands load
`.env`, and `DATABASE_URL` selects the database to migrate.
`make db-diff` prompts for the new migration name.

```shell
make db
make db-diff
make db-migrate
make db-migrate-status
make db-migration-build
make db-down
```

`make db-migration-build` packages Atlas, the versioned SQL files, and
`atlas.sum` as the local `db-migration:dev` image. The image runs pending
migrations on startup using `DATABASE_URL`. Migration generation uses the
`local` environment in the root `atlas.hcl`; local development and CI also use
it to apply migrations. The migration image uses the `prod` environment.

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

Infrastructure is defined in `docker-compose.db.yaml`. The separate
`docker-compose.local.yaml` runs the locally built API image on the same Docker
network. Both projects join the external `go-everywhere` network, so the API
reaches PostgreSQL at `postgres:5432`.

```shell
make docker-build
make docker-run
make docker-down
make db-down
```
