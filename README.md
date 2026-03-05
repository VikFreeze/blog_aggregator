# gator – a lightweight RSS aggregator

**gator** is a tiny, terminal based RSS reader written in Go.  
It keeps feeds, posts and users in a Postgres database, lets you
follow feeds, run a background fetcher and browse the newest posts
directly from the shell.


---

## Prerequisites

| What you need | Why |
|----------------|-----|
| **PostgreSQL** | gator stores feeds, posts and users in a Postgres database.  Create an empty DB and note the connection URL (e.g. `postgres://user:pass@localhost:5432/gator?sslmode=disable`). |
| **Go 1.22+** | The project is written in Go and uses modules.  Download the latest release from https://go.dev/ and make sure `go` is on your `$PATH`. |
| **Goose** (v3) | Command line tool for running the SQL migrations that ship with gator. install with `go install github.com/pressly/goose/v3/cmd/goose@latest` |

---

## Installing the `gator` CLI

```bash
# Install the binary into $GOPATH/bin (or $HOME/go/bin)
go install github.com/VikFreeze/blog_aggregator
```

> **Tip:**  
> If you don’t already have a Go workspace, the default installation
> path is `$HOME/go/bin`.  Add that to your `$PATH` to run `gator`
> from any directory.

---

## Setting up the database

```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
sudo service postgresql start
```

Ensure the installation worked. The psql command-line utility is the default client for Postgres. Use it to make sure you're on version 15+ of Postgres:
```bash
psql --version
```

Connect to the server
```bash
sudo -u postgres psql
```

Create a new database. I called mine gator
```postgres
CREATE DATABASE gator;
```

Connect to the new database:
```postgres
\c gator
```

Set the user password:
```postgres
ALTER USER postgres PASSWORD 'postgres';
```

## Setting up the configuration

`gator` reads its configuration from a JSON file that defaults to
`$HOME/.gatorconfig.json`.  Create the file with at least the database
connection string:

```json
# $HOME/.gatorconfig.json
{
  "db_url": "postgres://user:pass@localhost:5432/gator?sslmode=disable"
}

# Optional: specify the user that will be used for all subsequent commands
"current_user_name": "alice"
```

After the config file is in place, from the /sql/schema folder run the
migrations to create the tables, note the absence of `?sslmode=disable`:

```bash
goose postgres "postgres://user:pass@localhost:5432/gator" up
```

This will create the `users`, `feeds`, `feed_follows` and `posts`
tables that gator uses.

---

## Running the program

Once the database is up and the config file exists, register a account:

```bash
gator register <username>
```

And then register a RSS Feed:

```bash
gator addfeed "Boot.dev Blog" "https://www.boot.dev/blog/index.xml"
```

---

## A quick tour of commands

| Command | What it does | Example |
|---------|--------------|---------|
| `login` | Sign in as a user. | `gator login` |
| `register` | Register a new user. | `gator register <username>` |
| `users` | List all users. | `gator users` |
| `addfeed` | Add a new RSS feed to follow. | `gator addfeed <Feed Name> <Feed URL>` |
| `follow` | Follow a feed added by another user. | `gator follow <Feed URL>` |
| `following` | List all feeds your are following | `gator following` |
| `unfollow` | Unfollow a feed you were folloeing | `gator unfollow <Feed URL>` |
| `feeds` | List all feeds. | `gator feeds` |
| `agg` | Start a long running background fetcher that runs every `given time interal`, 1m for example | `gator agg 1m` |
| `browse` | View the newest posts from all feeds you follow. | `gator browse 10` |


---

## Running the aggregator

The heart of gator is the `agg` command.  It runs a loop that fetches
the next RSS feed from the DB, parses it, stores new posts and
waits for the next tick.

```bash
# Run the aggregator, asking for a new fetch every 1 minute
gator agg 1m
```

You can interrupt the loop with `Ctrl+C`.

---

## Browsing posts

After a few feeds have been fetched you can view the newest posts
directly from the terminal:

```bash
# Show the two newest posts (default)
gator browse

# Show the five newest posts
gator browse 5
```

Each post is printed with its title, publication date, URL and a
short description if available.
