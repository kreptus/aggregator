package main

import (
	"gator/internal/config"
	"log"
	"os"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	programState := &state{
		cfg: &cfg,
	}
	
	cmds := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
	
	cmds.register("login", handlerLogin)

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

