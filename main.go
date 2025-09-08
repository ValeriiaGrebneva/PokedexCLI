package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ValeriiaGrebneva/pokedexcli/internal/cacheAll"
)

type cliCommand struct {
	name        string
	description string
	callback    func(urls_struct *config, parameters []string) error
}

type config struct {
	BaseLink     *string
	Next         *string
	Previous     *string
	Cache        cacheAll.Cache
	ListPokemons map[string]Json_struct_pokemon_caught
}

func cleanInput(text string) []string {
	var divided_string []string
	splitted := strings.Split(text, " ")
	for _, string1 := range splitted {
		string2 := strings.Trim(string1, " ")
		if string2 != "" {
			divided_string = append(divided_string, strings.ToLower(string2))
		}
	}
	return divided_string
}

func getParameters(text_scanned []string) (string, []string) {
	if len(text_scanned) == 0 {
		return "", []string{}
	}

	var first_word string
	parameters := []string{}

	for i, word := range text_scanned {
		if i == 0 {
			first_word = word
		} else {
			parameters = append(parameters, word)
		}
	}

	return first_word, parameters
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cacheNew := cacheAll.NewCache(5 * time.Second)

	link := "https://pokeapi.co/api/v2/location-area/"
	urls_struct := config{
		BaseLink:     &link,
		Next:         nil,
		Previous:     nil,
		Cache:        cacheNew,
		ListPokemons: map[string]Json_struct_pokemon_caught{},
	}

	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text_scanned := cleanInput(scanner.Text())

		first_word, parameters := getParameters(text_scanned)

		map_commands := get_commands()

		command_from_map, exists := map_commands[first_word]
		if exists {

			err := command_from_map.callback(&urls_struct, parameters)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
