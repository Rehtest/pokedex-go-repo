package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		text := scanner.Text()
		words := cleanInput(text)
		fmt.Printf("Your command was: %s\n", words[0])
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
