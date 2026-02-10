package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type wordFreq struct {
	word string
	freq int
}

func readFile(pathToFile string) string {
	data, _ := os.ReadFile(pathToFile)
	return string(data)
}

func filterCharsAndNormalize(strData string) string {
	var b strings.Builder
	b.Grow(len(strData))
	prevSpace := false
	for i := 0; i < len(strData); i++ {
		c := strData[i]
		if c >= 'A' && c <= 'Z' {
			b.WriteByte(c + 32)
			prevSpace = false
		} else if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteByte(c)
			prevSpace = false
		} else if !prevSpace {
			b.WriteByte(' ')
			prevSpace = true
		}
	}
	return b.String()
}

func scan(strData string) []string {
	return strings.Fields(strData)
}

func removeStopWords(wordList []string) []string {
	content, _ := os.ReadFile("../stop_words.txt")
	stopWords := make(map[string]bool)
	for w := range strings.SplitSeq(string(content), ",") {
		stopWords[w] = true
	}
	for c := 'a'; c <= 'z'; c++ {
		stopWords[string(c)] = true
	}

	result := make([]string, 0, len(wordList))
	for _, w := range wordList {
		if !stopWords[w] {
			result = append(result, w)
		}
	}
	return result
}

func frequencies(wordList []string) map[string]int {
	// fmt.Fprintf(os.Stderr, "words in wordList: %d\n", len(wordList))
	// initial capacity is a poorly informed guess
	wordFreqs := make(map[string]int, len(wordList)/5)
	for _, w := range wordList {
		wordFreqs[w]++
	}
	// fmt.Fprintf(os.Stderr, "pairs in wordFreqs: %d\n", len(wordFreqs))
	return wordFreqs
}

func sortFreqs(wordFreqMap map[string]int) []wordFreq {
	pairs := make([]wordFreq, 0, len(wordFreqMap))
	for w, f := range wordFreqMap {
		pairs = append(pairs, wordFreq{w, f})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].freq > pairs[j].freq
	})
	return pairs
}

func printAll(wordFreqs []wordFreq) {
	if len(wordFreqs) > 0 {
		fmt.Println(wordFreqs[0].word, "-", wordFreqs[0].freq)
		printAll(wordFreqs[1:])
	}
}

func main() {
	result := sortFreqs(frequencies(removeStopWords(scan(filterCharsAndNormalize(readFile(os.Args[1]))))))
	printAll(result[:min(25, len(result))])
}
