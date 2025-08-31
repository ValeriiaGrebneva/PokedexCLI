package main

import (
	"fmt"
	"os"
)

func get_commands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	commands := ""
	map_commands := get_commands()
	for key, value := range map_commands {
		commands = commands + key + ": " + value.description + "\n"
	}
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n%s", commands)
	return nil
}
