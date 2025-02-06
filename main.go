package main

import (
    "log"
	"os"
    "gator/internal/config"
	"gator/internal/commands"
	"gator/internal/state"
	"gator/internal/handler"
	"gator/internal/command"
)

func main() {	
	// Read the config file
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	
	// Create a new instance of the state struct
	s := &state.State{
		Config: cfg,
	}
	
	// Create a new instance of the commands struct
	cmds := commands.NewCommands()
		
    // Register a handler function for the login command
    cmds.Register("login", handler.HandlerLogin)
    cmds.Register("agg", handler.HandlerAgg)
    // Get the command-line arguments passed in by the user
    args := os.Args[1:]

    // Check if there are enough arguments
    if len(args) < 1 {
        log.Fatal("not enough arguments")
    }

    // Create a new command instance
    cmd := command.Command{
        Name: args[0],
        Args: args[1:],
    }

    // Run the given command
    err = cmds.Run(s, cmd)
    if err != nil {
        log.Fatal(err)
    }
}