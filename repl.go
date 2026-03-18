package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next     string
	Previous string
}

type areaResponse struct {
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}

func cleanInput(text string) []string {
	trimmed := strings.Trim(text, " ")
	trimmed = strings.ToLower(trimmed)

	return strings.Fields(trimmed)
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}

func commandHelp(c *config) error {
	message := `Welcome to the Pokedex!
Usage:

`

	builder := &strings.Builder{}
	builder.WriteString(message)

	commands := getCommands()

	for _, val := range commands {
		builder.WriteString(fmt.Sprintf("%s: %s\n", val.name, val.description))
	}

	message = builder.String()

	fmt.Println(message)

	return nil
}

func commandMap(c *config) error {
	baseUrl := "https://pokeapi.co/api/v2/location-area"

	if c.Next != "" {
		baseUrl = c.Next
	}

	return fetchAndPrint(baseUrl, c)
}

func commandMapb(c *config) error {
	if c.Previous == "" {
		fmt.Println("You're on the first page")
		return nil
	}

	return fetchAndPrint(c.Previous, c)
}

func getAreas(url string) (areaResponse, error) {
	var areas areaResponse
	res, err := http.Get(url)

	if err != nil {
		return areas, err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return areas, fmt.Errorf("Failed to fetch. Server responded with code %d", res.StatusCode)
	}

	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&areas); err != nil {
		return areas, err
	}

	return areas, nil
}

func fetchAndPrint(url string, c *config) error {
	areas, err := getAreas(url)

	if err != nil {
		return err
	}

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	c.Next = areas.Next
	c.Previous = areas.Previous

	return nil
}

func getCommands() map[string]cliCommand {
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
			description: "Displays 20 areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 areas",
			callback:    commandMapb,
		},
	}
}
