package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
		"map": {
			name:        "map",
			description: "Displays the names of 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of 20 previous locations",
			callback:    commandMapb,
		},
	}
}

func commandExit(urls_struct *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(urls_struct *config) error {
	commands := ""
	map_commands := get_commands()
	for key, value := range map_commands {
		commands = commands + key + ": " + value.description + "\n"
	}
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n%s", commands)
	return nil
}

func commandMap(urls_struct *config) error {
	res, err := http.Get(*urls_struct.Next)
	if err != nil {
		return err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	json_response := Json_struct{}
	err = json.Unmarshal(body, &json_response)
	if err != nil {
		return err
	}

	urls_struct.Previous = &json_response.Previous
	urls_struct.Next = &json_response.Next

	for _, result := range json_response.Results {
		fmt.Println(result.Name)
	}

	return nil
}

func commandMapb(urls_struct *config) error {
	if urls_struct.Previous == nil || *urls_struct.Previous == "" {
		fmt.Println("You're on the first page")
		return nil
	}

	res, err := http.Get(*urls_struct.Previous)
	if err != nil {
		return err
	}
	
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	json_response := Json_struct{}
	err = json.Unmarshal(body, &json_response)
	if err != nil {
		return err
	}

	urls_struct.Previous = &json_response.Previous
	urls_struct.Next = &json_response.Next

	for _, result := range json_response.Results {
		fmt.Println(result.Name)
	}

	return nil
}
