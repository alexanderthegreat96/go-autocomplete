package core

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func LoadDictionary(trie *Trie, filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		word := strings.TrimSpace(scanner.Text())
		if word != "" {
			trie.Insert(strings.ToLower(word))
			count++
		}
	}
	return count, scanner.Err()
}

func DisplayResults(query string, suggestions []string) {
	fmt.Print("\033[H\033[2J")
	fmt.Println("────────────────────────────────────────────────────")
	fmt.Println("Trie / Prefix-Tree Auto-Complete Concept 0.0.1 ALPHA")
	fmt.Println("────────────────────────────────────────────────────")
	fmt.Printf("Search: %s\n", query)
	fmt.Println("-------------------------")

	if len(suggestions) == 0 {
		fmt.Println("  (No results found)")
		return
	}

	for i, word := range suggestions {
		if i >= 10 {
			fmt.Printf("  ... and %d more\n", len(suggestions)-10)
			break
		}
		fmt.Printf("  > %s\n", word)
	}
}
