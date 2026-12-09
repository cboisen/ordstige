package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type Edge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

func hammingDistance(a, b []rune) int {
	dist := 0
	for i := range a {
		if a[i] != b[i] {
			dist++
		}
	}
	return dist
}

func writeJSON(filename string, v any) error {
	out, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer out.Close()

	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}

func main() {
	file, err := os.Open("five-letter-words.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if word := scanner.Text(); word != "" {
			words = append(words, word)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	if err := writeJSON("nodes.json", words); err != nil {
		panic(err)
	}
	fmt.Printf("Wrote %d words to nodes.json\n", len(words))

	runes := make([][]rune, len(words))
	for i, w := range words {
		runes[i] = []rune(w)
	}

	var edges []Edge
	for i := range words {
		for j := i + 1; j < len(words); j++ {
			if hammingDistance(runes[i], runes[j]) == 1 {
				edges = append(edges, Edge{
					Source: words[i],
					Target: words[j],
				})
			}
		}
	}

	if err := writeJSON("edges.json", edges); err != nil {
		panic(err)
	}
	fmt.Printf("Wrote %d edges to edges.json\n", len(edges))
}
