package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/alexanderthegreat96/autocomplete/core"
)

const DICT_FILE_PATH string = "words_alpha.txt"

func main() {
	fmt.Println("────────────────────────────────────────────────────")
	fmt.Println("Trie / Prefix-Tree Auto-Complete Concept 0.0.1 ALPHA")
	fmt.Println("────────────────────────────────────────────────────")

	autocomplete := core.NewTrie()
	start := time.Now()
	count, err := core.LoadDictionary(autocomplete, DICT_FILE_PATH)

	if err != nil {
		fmt.Printf(" [!] Error loading dictionary: %v\n", err)
		os.Exit(1)
	}

	elapsed := time.Since(start)

	fmt.Printf(" [+] Dictionary Status: ONLINE\n")
	fmt.Printf(" [+] Indexing: %d words mapped\n", count)
	fmt.Printf(" [+] Build Time: %v\n", elapsed)
	fmt.Printf(" [+] Command: Type ':exit' to quit\n")
	fmt.Println("────────────────────────────────────────────────────")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("\nEnter prefix: ")
		input, _ := reader.ReadString('\n')
		query := strings.TrimSpace(input)

		if query == ":exit" {
			break
		}

		results := autocomplete.Suggest(query)
		core.DisplayResults(query, results)
	}
}
