package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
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

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text_scanned := cleanInput(scanner.Text())

		first_word := ""
		if len(text_scanned) != 0 {
			first_word = first_word + text_scanned[0]
		}

		map_commands := get_commands()

		command_from_map, exists := map_commands[first_word]
		if exists {
			err := command_from_map.callback()
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
