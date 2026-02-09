package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

type wordFreq struct {
	word string
	freq int
}

// The shared mutable data
var data []rune
var words []string
var wordFreqs []wordFreq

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
	for w := range strings.SplitSeq(string(content), ",") {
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
			if wordFreqs[i].word == w {
				wordFreqs[i].freq++
				found = true
				break
			}
		}
		if !found {
			wordFreqs = append(wordFreqs, wordFreq{w, 1})
		}
	}
}

func sortFreqs() {
	sort.Slice(wordFreqs, func(i, j int) bool {
		return wordFreqs[i].freq > wordFreqs[j].freq
	})
}

func main() {
	readFile(os.Args[1])
	filterCharsAndNormalize()
	scan()
	removeStopWords()
	frequencies()
	sortFreqs()

	for i := range min(25, len(wordFreqs)) {
		fmt.Println(wordFreqs[i].word, "-", wordFreqs[i].freq)
	}
}
