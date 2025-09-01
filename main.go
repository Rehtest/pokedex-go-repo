package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	pokecache "github.com/Rehtest/pokedex/internal"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, []string) error
}

type Config struct {
	Next     string
	Previous string
	Input    string
	Cache    *pokecache.Cache
}

type Location struct {
	Name string
	URL  string
}

type LocationResponse struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

type ExploreResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

var supportedCommands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex application",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Display help information",
		callback:    commandHelp,
	},
	"map": {
		name:        "locations",
		description: "List all locations",
		callback:    commandLocations,
	},
	"mapb": {
		name:        "locations backward",
		description: "List previous locations",
		callback:    commandLocations,
	},
	"explore": {
		name:        "explore",
		description: "Explore a specific location",
		callback:    exploreLocation,
	},
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cache := pokecache.NewCache(5 * time.Minute)
	config := &Config{Cache: cache}
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		// Guard against empty input
		text := scanner.Text()
		if len(text) == 0 {
			continue
		}

		commandAndArgs := cleanInput(text)
		command := commandAndArgs[0]
		args := commandAndArgs[1:]
		config.Input = command
		if cmd, exists := supportedCommands[command]; exists {
			if err := cmd.callback(config, args); err != nil {
				fmt.Println("Error executing command:", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	splitFunction := func(r rune) bool {
		return r == ' ' || r == ',' || r == ';'
	}

	splitString := strings.FieldsFunc(text, splitFunction)

	var cleanedInput []string
	for _, word := range splitString {
		word = strings.ToLower(strings.TrimSpace(word))
		cleanedInput = append(cleanedInput, word)
	}
	return cleanedInput
}

func commandExit(config *Config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *Config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage: \n\n")

	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: List all locations")
	fmt.Println("mapb: List previous locations")
	return nil
}

func commandLocations(config *Config, args []string) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	// Handle pagination
	if config.Input == "map" && config.Next != "" {
		url = config.Next
	} else if config.Input == "mapb" {
		if config.Previous != "" {
			url = config.Previous
		} else {
			fmt.Println("you're on the first page")
			return nil
		}
	}

	// ✅ Check cache first
	if cachedData, found := config.Cache.Get(url); found {
		var locationResp LocationResponse
		if err := json.Unmarshal(cachedData, &locationResp); err == nil {
			fmt.Println("Fetched from cache:")
			for _, location := range locationResp.Results {
				fmt.Println(location.Name)
			}
			config.Next = locationResp.Next
			config.Previous = locationResp.Previous
			return nil
		}
	}

	// Fetch from API
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch locations: %v", err)
	}
	defer resp.Body.Close()

	var locationResp LocationResponse
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&locationResp); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	// ✅ Store in cache
	data, err := json.Marshal(locationResp)
	if err == nil {
		config.Cache.Add(url, data)
	}

	// Display locations
	for _, location := range locationResp.Results {
		fmt.Println(location.Name)
	}

	config.Next = locationResp.Next
	config.Previous = locationResp.Previous
	return nil
}

func exploreLocation(config *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a location area name, e.g. 'explore pastoria-city-area'")
	}
	area := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + area

	// Check cache first
	if cachedData, found := config.Cache.Get(url); found {
		var exploreResp ExploreResponse
		if err := json.Unmarshal(cachedData, &exploreResp); err == nil {
			printExploreResults(area, exploreResp)
			return nil
		}
	}

	// Fetch from API
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch location area: %v", err)
	}
	defer resp.Body.Close()

	var exploreResp ExploreResponse
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&exploreResp); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	// Store in cache
	data, err := json.Marshal(exploreResp)
	if err == nil {
		config.Cache.Add(url, data)
	}

	printExploreResults(area, exploreResp)
	return nil
}

func printExploreResults(area string, resp ExploreResponse) {
	fmt.Printf("Exploring %s...\n", area)
	fmt.Println("Found Pokemon:")
	for _, encounter := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
}
