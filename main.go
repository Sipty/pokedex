package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"bufio"
)

type cliCommand struct {
	name 				string
	description string
	callback 		func(*Config) error
}

type resultsLocArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type locationArea struct {
	Count    int              `json:"count"`
	Next     string           `json:"next"`
	Prev string           `json:"previous"`
	Results  []resultsLocArea `json:"results"`
}

// Holds command details
type Config struct {
	mapNext string
	mapPrev string
}

var commands map[string]cliCommand

func init() {
	commands = map[string]cliCommand {
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:				 "help",
			description: "Displays a help message",
			callback: 	 commandHelp,
		},
		"map": {
			name:				 "map",
			description: "Displays a map of regions",
			callback: 	 commandNap,
		},
		"mapb": {
			name:				 "mapb",
			description: "Displays the prev map of regions",
			callback: 	 commandNapb,
		},
	}
}

func cleanInput(text string) string  {
	lowered := strings.ToLower(text)
	words := strings.Fields(lowered)
	return words[0]
}

func commandExit(conf *Config) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil 
}

func commandHelp(conf *Config) error {
	fmt.Println("Welcome to the Pokedex!")

	for k, v := range commands {
		fmt.Printf("%s:\n	%s\n", k, v.description)
	}
	return nil 
}

func commandNap(conf *Config) error {
	// Yes, its supposed to be commandMap, but this is funnier. 
	// I am not allowing for my dreams to be memes!!!
	
	if conf.mapNext == "" {
		conf.mapNext = "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	}

	locations := getRequest(conf.mapNext)

	conf.mapNext = locations.Next
	conf.mapPrev = locations.Prev


	// Pretty print the result :) 
	pretty, _ := json.MarshalIndent(locations, "", "  ")
	fmt.Println(string(pretty))

	return nil 
}

func commandNapb(conf *Config) error {
	// Yes, the N in the title is a joke, haha!
	
	if conf.mapPrev == "" {
		fmt.Println("Already on mage 1! ✨")

		return nil
	}

	locations := getRequest(conf.mapPrev)
	conf.mapNext = locations.Next
	conf.mapPrev = locations.Prev

	// Pretty print the result :) 
	pretty, _ := json.MarshalIndent(locations, "", "  ")
	fmt.Println(string(pretty))
	
	return nil
}

func getRequest(addr string) locationArea {
	
	res, err := http.Get(addr)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d\nbody: %s\n", res.StatusCode, body)
	}

	locations := locationArea{}
	if err := json.Unmarshal(body, &locations); err != nil {
		log.Fatal(err)
	}

	return locations 
}

func main() {
	// An artificial input source.
	scanner := bufio.NewScanner(os.Stdin)
	

	config := Config{}

	fmt.Print("Enter your command: ")
	// Infini-loop
	for scanner.Scan() {
		//	fmt.Printf("Your command was: %s\n", cleanInput(scanner.Text()))
		command := cleanInput(scanner.Text()) 
		if commands[command].description != "" {
			commands[command].callback(&config)
			fmt.Print("Enter your command:")
			continue
		}
		fmt.Printf("Unknown command %s \nEnter your command: ", command)
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Invalid input: %s", err)
	}
}
