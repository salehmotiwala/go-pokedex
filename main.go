package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	supportedCommands := getCommands()
	config := config{}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		input := scanner.Text()
		cleanedInput := cleanInput(input)
		cmd := cleanedInput[0]

		cmdDetails, exists := supportedCommands[cmd]

		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		err := cmdDetails.callback(&config)

		if err != nil {
			fmt.Printf("%v", err)
		}
	}
}
