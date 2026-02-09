package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

// The shared mutable data
var data []rune
var words []string
var wordFreqs [][2]interface{} // [word string, freq int]

func readFile(pathToFile string) {
	content, _ := os.ReadFile(pathToFile)
	data = []rune(string(content))
}

func filterCharsAndNormalize() {
	for i := range data {
		if !unicode.IsLetter(data[i]) && !unicode.IsDigit(data[i]) {
			data[i] = ' '
		} else {
			data[i] = unicode.ToLower(data[i])
		}
	}
}

func scan() {
	dataStr := string(data)
	words = append(words, strings.Fields(dataStr)...)
}

func removeStopWords() {
	content, _ := os.ReadFile("../stop_words.txt")
	stopWords := make(map[string]bool)
	for _, w := range strings.Split(string(content), ",") {
		stopWords[w] = true
	}
	for c := 'a'; c <= 'z'; c++ {
		stopWords[string(c)] = true
	}

	var filtered []string
	for _, w := range words {
		if !stopWords[w] {
			filtered = append(filtered, w)
		}
	}
	words = filtered
}

func frequencies() {
	for _, w := range words {
		found := false
		for i := range wordFreqs {
			if wordFreqs[i][0] == w {
				wordFreqs[i][1] = wordFreqs[i][1].(int) + 1
				found = true
				break
			}
		}
		if !found {
			wordFreqs = append(wordFreqs, [2]interface{}{w, 1})
		}
	}
}

func sortFreqs() {
	sort.Slice(wordFreqs, func(i, j int) bool {
		return wordFreqs[i][1].(int) > wordFreqs[j][1].(int)
	})
}

func main() {
	readFile(os.Args[1])
	filterCharsAndNormalize()
	scan()
	removeStopWords()
	frequencies()
	sortFreqs()

	limit := 25
	if len(wordFreqs) < limit {
		limit = len(wordFreqs)
	}
	for i := 0; i < limit; i++ {
		fmt.Println(wordFreqs[i][0], "-", wordFreqs[i][1])
	}
}
