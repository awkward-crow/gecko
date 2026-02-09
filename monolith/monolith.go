package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	// the global list of [word, frequency] pairs
	type wordFreq struct {
		word string
		freq int
	}
	var wordFreqs []wordFreq

	// the list of stop words
	stopWords := make(map[string]bool)
	data, _ := os.ReadFile("../stop_words.txt")
	for _, w := range strings.Split(string(data), ",") {
		stopWords[w] = true
	}
	for c := 'a'; c <= 'z'; c++ {
		stopWords[string(c)] = true
	}

	// iterate through the file one line at a time
	file, _ := os.Open(os.Args[1])
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text() + "\n" // Python's line iteration includes newline
		startChar := -1
		for i, c := range line {
			if startChar == -1 {
				if unicode.IsLetter(c) || unicode.IsDigit(c) {
					// We found the start of a word
					startChar = i
				}
			} else {
				if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
					// We found the end of a word. Process it
					found := false
					word := strings.ToLower(line[startChar:i])
					// Ignore stop words
					if !stopWords[word] {
						pairIndex := 0
						// Let's see if it already exists
						for j, pair := range wordFreqs {
							if word == pair.word {
								wordFreqs[j].freq++
								found = true
								pairIndex = j
								break
							}
						}
						if !found {
							wordFreqs = append(wordFreqs, wordFreq{word, 1})
						} else if len(wordFreqs) > 1 {
							// We may need to reorder
							for n := pairIndex - 1; n >= 0; n-- {
								if wordFreqs[pairIndex].freq > wordFreqs[n].freq {
									// swap
									wordFreqs[n], wordFreqs[pairIndex] = wordFreqs[pairIndex], wordFreqs[n]
									pairIndex = n
								}
							}
						}
					}
					// Let's reset
					startChar = -1
				}
			}
		}
	}
	file.Close()

	// Print top 25
	limit := 25
	if len(wordFreqs) < limit {
		limit = len(wordFreqs)
	}
	for i := 0; i < limit; i++ {
		fmt.Println(wordFreqs[i].word, "-", wordFreqs[i].freq)
	}
}
