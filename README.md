# Gator

A command-line RSS feed aggregator build with Go and PostgreSQL.

## Prerequisites

Before running Gator, ensure the following are installed:
- Go (1.21+)
- PostgreSQL (14+)
- Goose
- sqlc (optional)

## Installation & Setup

1. Clone the repo.
2. Create a PostgreSQL database:
```bash
psql -U postgres -c "CREATE DATABSE gator;"
```
3. Run database migrations:
```bash
goose -dir sql/schema postgres "postgres://<user>:<pwd>@localhost:5432/gator?sslmode=disable" up
```
4. Create the configuration file
Create a `~/.gatorconfig.json` file in your home directory with your PostgreSQL connection string:
```json
{
  "db_url": "postgres://<user>:<pwd>@localhost:5432/gator?sslmode=disable"
}
```

## Usage

### User Management
- Register a new user and automatically log in:
```bash
gator register <username>
```
- Log in as an existing user:
```bash
gator login <username>
```
- List all registered users:
```bash
gator users
```
- Reset the databse
```bash
gator reset
```

### Managing Feeds
- Add a new RSS feed
```bash
gator addfeed <feed_name> <feed_url>
```
- List all feeds in the database:
```bash
gator feeds
```
- Follow an existing feed:
```bash
gator follow <feed_url>
```
- List feeds followed by current user:
```bash
gator following
```
- Unfollow a feed:
```bash
gator unfollow <feed_url>
```

### Aggregating & Reading Posts
- Start the background feed aggregator:
```bash
gator agg <time_between_reqs>
# Ex.: gator agg 1m30s
```
- Browse recent posts from followed feeds:
```bash
gator browse [limit]
# Ex.: gator browse 5
```

## Tech Stack
- Language: Go
- Database: PostgreSQL (`lib/pq`)
- Query Generation: `sqlc`
- Migrations: `goose`


