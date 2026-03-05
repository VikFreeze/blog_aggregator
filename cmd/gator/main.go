package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"

	gconfig "github.com/VikFreeze/blog_aggregator/internal/config"
	"github.com/VikFreeze/blog_aggregator/internal/database"
)

func main() {
	cfg, err := gconfig.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to read config: %v\n", err)
		os.Exit(1)
	}
	state := &State{Conf: cfg}

	db, err := sql.Open("postgres", state.Conf.DBUrl)
	dbQueries := database.New(db)

	state.db = dbQueries

	commands := &Commands{}
	commands.Register("login", handlerLogin)
	commands.Register("register", handlerRegister)
	commands.Register("reset", handlerReset)
	commands.Register("users", handlerUsers)
	commands.Register("agg", handlerAgg)
	commands.Register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.Register("feeds", handlerGetFeeds)
	commands.Register("follow", middlewareLoggedIn(handlerFollow))
	commands.Register("following", middlewareLoggedIn(handlerFollowing))
	commands.Register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.Register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "❌ No command provided. Usage: gator <command> [args...]")
		os.Exit(1)
	}

	cmd := Command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}
	if err := commands.Run(state, cmd); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		os.Exit(1)
	}
}
