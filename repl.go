package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	lowerText := strings.ToLower(text)
	return strings.Fields(lowerText)
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	commands := getCommands()

	for {

		fmt.Print("Pokedex > ")

		if scanner.Scan() {
			input := scanner.Text()
			words := cleanInput(input)

			if len(words) == 0 {
				continue
			}

			command := words[0]
			args := []string{}
			if len(words) > 1 {
				args = words[1:]
			}

			if command, exists := commands[command]; exists {
				if err := command.callback(cfg, args...); err != nil {
					fmt.Println(err)
				}
				continue
			} else {
				fmt.Println("Unknown command")
				continue
			}
		}

	}
}
