# Migrations

Applied with [`golang-migrate/migrate`](https://github.com/golang-migrate/migrate).

```bash
# install once:
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# from backend/:
make migrate                   # apply all up migrations
migrate -path ./migrations \
        -database "$DATABASE_URL" up 1   # apply just the next migration
migrate -path ./migrations \
        -database "$DATABASE_URL" down 1 # roll back the most recent
```

## Conventions

- Files are numbered with a 4-digit prefix: `0001_init.up.sql`,
  `0001_init.down.sql`, then `0002_*.sql`, etc.
- Once a migration ships to production, **never edit the up file**;
  add a new migration that fixes the issue.
- Each migration is wrapped in a single `BEGIN; ... COMMIT;` so partial
  applies leave the schema untouched.
- Down migrations are written in reverse dependency order.

## Adding a migration

1. Pick the next number.
2. Create both `*.up.sql` and `*.down.sql`.
3. Apply locally with `make migrate`.
4. Test the down with `migrate -path ./migrations -database "$DATABASE_URL" down 1`.
