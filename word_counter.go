package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func count_word_chunck() {
	file, err := os.Open("golang.txt")

	if err != nil {
		fmt.Println("error opening file", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	wordCount := make(map[string]int)

	for scanner.Scan() {
		line := scanner.Text()
		words := strings.Fields(line)
		for _, word := range words {
			word = strings.ToLower(word)
			word = strings.Trim(word, ",.?\"'()")
			wordCount[word]++
		}

		if err := scanner.Err(); err != nil {
			fmt.Println(" error reading file", err)
			return
		}

		fmt.Println(" word frequency : ---- >")
		for word, count := range wordCount {
			fmt.Printf("%s : %d\n", word, count)
		}
	}

}
