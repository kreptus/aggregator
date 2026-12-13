package main

import (
	"gator/internal/config"
	"log"
	"os"
	"database/sql"
	"gator/internal/database"
	"context"
)
 // underscore tells Go we are importing it for its side effects
import _ "github.com/lib/pq"

type state struct {
	cfg *config.Config
	db *database.Queries
}

func middlewareLoggedIn(handler func(*state, command, database.User) error) func(*state, command) error {
	return func (s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err 
		}
		return handler(s, cmd, user)
	}
}


func main() {

	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		log.Fatalf("error reading database URL from config: %v", err)
	}
	defer db.Close()

	dbQueries := database.New(db)

	programState := &state{
		cfg: &cfg,
		db: dbQueries,
	}
	
	cmds := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
	
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddfeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	if len(os.Args) < 2 {
		log.Fatal("Usage: <command> [args...]")
	}
	cmd := command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}
	if err := cmds.run(programState, cmd); err != nil {
		log.Fatalf("failed to run command: %v\n", err)
	}
}

