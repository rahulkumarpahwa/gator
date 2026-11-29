# gator

gator is a command-line RSS feed aggregator written in Go. Register users, follow RSS feeds, scrape new posts on a schedule, and browse the latest posts from the feeds you follow.

## Prerequisites

To build and run gator you need:

- **Go** (1.27.1 or newer) — the Go toolchain
- **PostgreSQL** — a running Postgres server you can connect to

## Installation

Install the gator CLI with `go install`:

```bash
go install github.com/rahulkumarpahwa/gator@latest
```

This compiles a statically linked `gator` binary into `$GOPATH/bin` (usually `~/go/bin`). Make sure that directory is on your `PATH`.

Go programs are statically compiled binaries. After `go build` or `go install`, you can run `gator` without the Go toolchain installed. `go run .` is for development only — use the installed `gator` binary for production use.

## Configuration

Create a `.gatorconfig.json` file in the directory where you run gator:

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url` — connection string for your Postgres instance. Update the host, port, database, user, and password as needed.
- `current_user_name` — the logged-in user. This is set automatically when you run `login` or `register`; you can leave it empty initially.

## Database setup

1. Create the database:

   ```bash
   createdb gator
   ```

2. Apply the schema migrations in `sql/schema/` in order:

   ```bash
   psql "$DATABASE_URL" -f sql/schema/001_users.sql
   psql "$DATABASE_URL" -f sql/schema/002_feeds.sql
   psql "$DATABASE_URL" -f sql/schema/003_feed_follows.sql
   psql "$DATABASE_URL" -f sql/schema/004_feeds_add_last_fetched_at.sql
   psql "$DATABASE_URL" -f sql/schema/005_posts.sql
   ```

## Usage

Run gator with a command and optional arguments:

```bash
# Development
go run . <command> [args...]

# Production (installed binary)
gator <command> [args...]
```

### Commands

- `login <name>` — Log in as an existing user (sets the current user in config).
- `register <name>` — Register a new user and make them the current user.
- `users` — List all registered users. The current user is marked `* (current)`.
- `reset` — Delete all users from the database.
- `agg <duration>` — Continuously scrape all feeds every `<duration>` (for example `1s`, `1m`, or `1h`). Runs until interrupted.
- `addfeed <name> <url>` — Add a new RSS feed and follow it. Requires login.
- `feeds` — List all feeds and the users who added them.
- `follow <url>` — Follow a feed. Requires login.
- `following` — List the feeds you follow. Requires login.
- `unfollow <url>` — Stop following a feed. Requires login.
- `browse <limit>` — Show recent posts from the feeds you follow. `<limit>` defaults to `2`. Requires login.

Commands marked "Requires login" need `current_user_name` set in `.gatorconfig.json` — run `login` or `register` first.

### Example workflow

```bash
gator register alice
gator addfeed "Go Blog" https://blog.golang.org/atom.xml
gator agg 1m &
gator following
gator browse 5
```

## Project layout

- `main.go` — CLI entry point and command dispatch
- `commands.go` — command registry
- `handler_user.go` — login, register, reset, and users handlers
- `hander_aggregator.go` — agg, addfeed, feeds, follow, following, unfollow, and browse handlers
- `scrapeFeeds.go` — RSS fetching and post persistence
- `middleware.go` — logged-in middleware
- `internal/config/` — reading and writing `.gatorconfig.json`
- `internal/database/` — sqlc-generated data access layer
- `sql/schema/` — Postgres schema migrations
- `sql/queries/` — SQL queries used by sqlc

## License

No license specified. All rights reserved by the author.