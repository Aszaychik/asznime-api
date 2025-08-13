# Database Migration CLI (`cmd/migrate`)

A lightweight CLI tool for managing database schema migrations using [golang-migrate](https://github.com/golang-migrate/migrate) with MySQL. Executes SQL migration files from `database/sql/migrations`.

## Features

- **Up**: Apply pending migrations
- **Down**: Rollback migrations
- **Force**: Fix migration version (recover from failed migrations)
- **Version**: Check current migration status
- Environment variable support (`DB_DSN`)
- Automatic dirty state detection
- MySQL-specific optimizations

## Usage

```bash
go run cmd/migrate/main.go -action=<ACTION> [flags]
```

## Example 1

**Apply all pending migrations**

```bash
go run ./cmd/migrate -action up
```

## Example 2

**Rollback last 2 migrations**

```bash
go run ./cmd/migrate -action down -steps 2
```

## Example 3

**Force migration to specific version**

```bash
go run ./cmd/migrate -action force -version 5
```
