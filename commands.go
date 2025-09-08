package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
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
		"explore": {
			name:        "explore",
			description: "Displays a list of all the Pokémon located there",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Tries to catch the Pokémon: do not forget to write the name of the Pokémon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Prints characteristics of the caught Pokémon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints the names of all the caught Pokémon",
			callback:    commandPokedex,
		},
	}
}

func commandExit(urls_struct *config, parameters []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(urls_struct *config, parameters []string) error {
	commands := ""
	map_commands := get_commands()
	for key, value := range map_commands {
		commands = commands + key + ": " + value.description + "\n"
	}
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n%s", commands)
	return nil
}

func commandMap(urls_struct *config, parameters []string) error {
	if urls_struct.Next == nil {
		urls_struct.Next = urls_struct.BaseLink
	}

	body, exists := urls_struct.Cache.Get(*urls_struct.Next)
	if exists == false {
		res, err := get_request(*urls_struct.Next)
		if err != nil {
			return err
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		urls_struct.Cache.Add(*urls_struct.Next, body)
	} else {
		fmt.Println("cache was used!!!")
	}

	json_response := Json_struct_locations{}
	err := json.Unmarshal(body, &json_response)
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

func commandMapb(urls_struct *config, parameters []string) error {
	if urls_struct.Previous == nil || *urls_struct.Previous == "" {
		fmt.Println("You're on the first page")
		return nil
	}

	if *urls_struct.Previous == "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20" {
		*urls_struct.Previous = "https://pokeapi.co/api/v2/location-area/"
	}

	body, exists := urls_struct.Cache.Get(*urls_struct.Previous)

	if exists == false {
		res, err := get_request(*urls_struct.Previous)
		if err != nil {
			return err
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		urls_struct.Cache.Add(*urls_struct.Previous, body)
	} else {
		fmt.Println("cache was used!!!")
	}

	json_response := Json_struct_locations{}
	err := json.Unmarshal(body, &json_response)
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

func commandExplore(urls_struct *config, parameters []string) error {
	if len(parameters) != 1 {
		return fmt.Errorf("Wrong amount of parameters: %d instead of 1", len(parameters))
	}

	link := *urls_struct.BaseLink + parameters[0]

	body, exists := urls_struct.Cache.Get(link)
	if exists == false {
		res, err := get_request(link)
		if err != nil {
			return err
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		urls_struct.Cache.Add(link, body)
	} else {
		fmt.Println("cache was used!!!")
	}

	json_response := Json_struct_pokemons{}
	err := json.Unmarshal(body, &json_response)
	if err != nil {
		return err
	}

	for _, result := range json_response.PokemonEncounters {
		fmt.Println(result.Pokemon.Name)
	}

	return nil
}

func commandCatch(urls_struct *config, parameters []string) error {
	if len(parameters) != 1 {
		return fmt.Errorf("Wrong amount of parameters: %d instead of 1", len(parameters))
	}

	pokemon := parameters[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	link := "https://pokeapi.co/api/v2/pokemon/" + pokemon

	body, exists := urls_struct.Cache.Get(link)
	if exists == false {
		res, err := get_request(link)
		if err != nil {
			return err
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		urls_struct.Cache.Add(link, body)
	} else {
		fmt.Println("cache was used!!!")
	}

	json_response := Json_struct_pokemon_caught{}
	err := json.Unmarshal(body, &json_response)
	if err != nil {
		return err
	}

	chance := rand.Intn(100)
	if chance > json_response.BaseExperience / 10 {
		urls_struct.ListPokemons[pokemon] = json_response
		fmt.Printf("%s was caught!\n", pokemon)
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}

	return nil
}

func commandInspect(urls_struct *config, parameters []string) error {
	if len(parameters) != 1 {
		return fmt.Errorf("Wrong amount of parameters: %d instead of 1", len(parameters))
	}

	pokemon := parameters[0]
	characteristics, exists := urls_struct.ListPokemons[pokemon]
	if !exists {
		fmt.Printf("You haven't caught %s yet\n", pokemon) 
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon)
	fmt.Printf("Height: %d\n", characteristics.Height)
	fmt.Printf("Weight: %d\n", characteristics.Weight)
	fmt.Println("Stats:")
	for _, stat := range characteristics.Stats {
		fmt.Printf("   - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typePokemon := range characteristics.Types {
		fmt.Printf("   - %s\n", typePokemon.Type.Name)
	}

	return nil
}

func commandPokedex(urls_struct *config, parameters []string) error {
	fmt.Println("Your Pokedex:")
	for name, _ := range urls_struct.ListPokemons {
		fmt.Printf("   - %s\n", name)
	}

	return nil
}