package main

import (
	"encoding/csv"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func isOnlyLetters(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

func main() {
	// Open the dictionary
	file, err := os.Open("dictionary.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.Comma = ';'
	data, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}

	// Set of words
	words := make(map[string]bool)

	for _, row := range data {
		for _, col := range row {
			correctLength := utf8.RuneCountInString(col) == 5
			onlyLetters := isOnlyLetters(col)

			if correctLength && onlyLetters {
				words[strings.ToLower(col)] = true
			}
		}
	}

	for _, word := range slices.Sorted(maps.Keys(words)) {
		fmt.Println(word)
	}
}
