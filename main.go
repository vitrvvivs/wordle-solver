package main

import (
	"bufio"
	"os"
	"strings"
)

type Word [5]rune
type WordList []Word

func main() {
	file, err := os.Open("list.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var wordList WordList
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) == 5 {
			var word Word
			for i, r := range line {
				word[i] = r
			}
			wordList = append(wordList, word)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
